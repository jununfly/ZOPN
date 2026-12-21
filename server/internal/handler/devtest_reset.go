//go:build zopntest

package handler

import (
	"context"
	"fmt"

	"github.com/jununfly/zopn/server/internal/auth"
)

// resetDevTestAccounts resets every built-in test account (test0..9) back to its
// freshly-seeded state. It is the server-side implementation of the login page's
// "clear test data" checkbox (design plan §4.4, decisions Q5/Q11): checking it
// restores all ten accounts to factory, not just the one signing in — which is
// what makes a shared test box reusable.
//
// It deliberately touches ONLY the test accounts. Real users on the same box are
// never affected: every query here is scoped to an id resolved from a
// test{N}@zopn.test email.
func (h *Handler) resetDevTestAccounts(ctx context.Context) error {
	for _, username := range devTestUsernames {
		if err := h.resetDevTestAccount(ctx, username); err != nil {
			return fmt.Errorf("reset dev test account %q: %w", username, err)
		}
	}
	return nil
}

// membershipKey is a (user, workspace) pair held for post-commit cache invalidation.
type membershipKey struct {
	userID      string
	workspaceID string
}

// resetDevTestAccount tears down one test account and its footprint, then re-seeds
// it with a brand-new user id.
//
// The three revocation tiers (decision Q13) all run:
//
//	(a) business data: every workspace the account touches is deleted via
//	    DeleteWorkspace's full cascade (issues, comments, agents, chat, VCS,
//	    channel and label rows), then re-created fresh by ensureDevTestAccount;
//	(b) credentials: zopn_/PAT, mat_/task and mdt_/daemon tokens are deleted, and
//	    their cache entries (PATCache / DaemonTokenCache / MembershipCache) are
//	    dropped after the commit so a cached credential cannot outlive the row;
//	(c) sessions: the user row is deleted and re-seeded under a NEW id, so any
//	    outstanding stateless JWT (old "sub") no longer resolves and the auth
//	    middleware refuses it; ActiveAccountStates().MarkDeleted makes the old id
//	    fail fast on this node too.
//
// Re-seeding happens in its own transaction (ensureDevTestAccount) after the
// teardown commits, so a reset never leaves a half-deleted account: either the
// old state is fully gone and the new one is seeded, or the teardown tx rolls back.
func (h *Handler) resetDevTestAccount(ctx context.Context, username string) error {
	email := devTestEmail(username)
	old, err := h.Queries.GetUserByEmail(ctx, email)
	if isNotFound(err) {
		// Nothing to tear down — just seed it.
		return h.ensureDevTestAccount(ctx, username)
	}
	if err != nil {
		return fmt.Errorf("look up user by email: %w", err)
	}
	oldID := uuidToString(old.ID)

	// Membership keys are captured before the workspaces are deleted, so the
	// membership cache can be cleared for exactly this (user, workspace) set.
	wsRows, err := h.Queries.ListWorkspaces(ctx, old.ID)
	if err != nil {
		return fmt.Errorf("list workspaces: %w", err)
	}
	memberships := make([]membershipKey, 0, len(wsRows))
	for _, w := range wsRows {
		memberships = append(memberships, membershipKey{userID: oldID, workspaceID: uuidToString(w.ID)})
	}

	tx, err := h.TxStarter.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin reset tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	qtx := h.Queries.WithTx(tx)

	// (a) business data — full workspace cascade.
	for _, w := range wsRows {
		if err := qtx.DeleteWorkspace(ctx, w.ID); err != nil {
			return fmt.Errorf("delete workspace: %w", err)
		}
	}
	// (b) credentials.
	patHashes, err := qtx.DeletePersonalAccessTokensByUser(ctx, old.ID)
	if err != nil {
		return fmt.Errorf("delete personal access tokens: %w", err)
	}
	if err := qtx.DeleteTaskTokensByUser(ctx, old.ID); err != nil {
		return fmt.Errorf("delete task tokens: %w", err)
	}
	daemonHashes, err := qtx.DeleteDaemonTokensByOwner(ctx, old.ID)
	if err != nil {
		return fmt.Errorf("delete daemon tokens: %w", err)
	}
	// Chat-app message bindings authenticate outside a token row.
	if err := qtx.DeleteChatAppBindingsByUser(ctx, old.ID); err != nil {
		return fmt.Errorf("delete chat app bindings: %w", err)
	}
	if err := qtx.DeleteVerificationCodesByEmail(ctx, email); err != nil {
		return fmt.Errorf("delete verification codes: %w", err)
	}
	// (c) the account itself. member / personal_access_token / task_token /
	// chat_session / feedback / notification_preference / pinned_item are ON
	// DELETE CASCADE and github_installation.connected_by_id is ON DELETE SET
	// NULL, so those need no action. The remaining foreign keys to "user"(id)
	// are NO ACTION or RESTRICT and would abort the delete, so release them
	// first (derived from the current schema):
	//   nullable → SET NULL: agent.archived_by, agent.owner_id,
	//     agent_runtime.owner_id, skill.created_by, workspace_invitation.invitee_user_id
	//   NOT NULL → delete row: workspace_invitation (inviter_id),
	//     lark_installation (installer_user_id)
	// If a future migration adds another non-cascade FK to "user", extend these
	// lists; a miss surfaces as an FK error here, which fails closed.
	for _, setNull := range []string{
		`UPDATE agent SET archived_by = NULL WHERE archived_by = $1`,
		`UPDATE agent SET owner_id = NULL WHERE owner_id = $1`,
		`UPDATE agent_runtime SET owner_id = NULL WHERE owner_id = $1`,
		`UPDATE skill SET created_by = NULL WHERE created_by = $1`,
		`UPDATE workspace_invitation SET invitee_user_id = NULL WHERE invitee_user_id = $1`,
	} {
		if _, err := tx.Exec(ctx, setNull, old.ID); err != nil {
			return fmt.Errorf("release user reference (%s): %w", setNull, err)
		}
	}
	for _, delRows := range []string{
		`DELETE FROM workspace_invitation WHERE inviter_id = $1`,
		`DELETE FROM lark_installation WHERE installer_user_id = $1`,
	} {
		if _, err := tx.Exec(ctx, delRows, old.ID); err != nil {
			return fmt.Errorf("delete user-referencing rows (%s): %w", delRows, err)
		}
	}
	// Delete the account row; the fresh id comes from ensureDevTestAccount
	// re-creating it after this commits.
	if _, err := tx.Exec(ctx, `DELETE FROM "user" WHERE id = $1`, old.ID); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit reset tx: %w", err)
	}

	// Post-commit: make the revocations take effect on the caches and the live
	// session registry. These are best-effort (each method is nil-safe and TTL-bounded),
	// mirroring afterAccountDeletionCommit.
	for _, hash := range patHashes {
		h.PATCache.Invalidate(ctx, hash)
	}
	for _, hash := range daemonHashes {
		h.DaemonTokenCache.Invalidate(ctx, hash)
	}
	for _, m := range memberships {
		h.MembershipCache.Invalidate(ctx, m.userID, m.workspaceID)
	}
	auth.ActiveAccountStates().MarkDeleted(ctx, oldID)

	// Re-seed with a new user id and a clean owner workspace + status catalog.
	return h.ensureDevTestAccount(ctx, username)
}
