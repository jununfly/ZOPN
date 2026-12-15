//go:build zopntest

package handler

import (
	"context"
	"fmt"

	"github.com/jununfly/zopn/server/internal/issuestatus"
	db "github.com/jununfly/zopn/server/pkg/db/generated"
)

// ensureDevTestAccounts idempotently materializes the ten built-in test accounts
// (test0..test9) and, for each, an owner workspace so that signing in drops the
// tester straight into a usable space instead of the create-workspace flow.
//
// It is called from the dev server startup path (also tag-gated) and is safe to
// run on every boot: an account/workspace that already exists is left as-is, so
// data a tester created between restarts survives a normal restart. The only
// thing that resets it is the explicit "clear test data" checkbox, handled by the
// reset cascade (design plan §4.4) — not by seed.
//
// Design: docs/plans/PLAN-dev-test-accounts.md (authority-id plan.dev-test-accounts).
//
// Unlike the public signup path, seed deliberately bypasses findOrCreateUser's
// IsEmailAccessAllowed / checkSignupAllowed gates: a shared test instance may run
// with ALLOW_SIGNUP=false or an email allowlist, and the *.@zopn.test accounts
// are not real signups — they are fixed scaffolding for that box. Each account is
// created in its own transaction so a partial failure never leaves an account
// half-wired.
func (h *Handler) ensureDevTestAccounts(ctx context.Context) error {
	for _, username := range devTestUsernames {
		if err := h.ensureDevTestAccount(ctx, username); err != nil {
			return fmt.Errorf("seed dev test account %q: %w", username, err)
		}
	}
	return nil
}

// ensureDevTestAccount creates one test account plus its owner workspace, each
// step guarded to be a no-op when the row already exists.
func (h *Handler) ensureDevTestAccount(ctx context.Context, username string) error {
	tx, err := h.TxStarter.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin seed tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // commit is the happy path; rollback is a no-op after commit

	qtx := h.Queries.WithTx(tx)
	email := devTestEmail(username)

	user, err := qtx.GetUserByEmail(ctx, email)
	if isNotFound(err) {
		user, err = qtx.CreateUser(ctx, db.CreateUserParams{
			Name:  username,
			Email: email,
		})
		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("look up user by email: %w", err)
	}

	// Owner workspace. Slug is the username so it is unique per test account and
	// stable across restarts; name is the shared "test" label.
	if _, err := qtx.GetWorkspaceBySlug(ctx, username); isNotFound(err) {
		ws, err := qtx.CreateWorkspace(ctx, db.CreateWorkspaceParams{
			Name:        devTestWorkspaceName,
			Slug:        username,
			IssuePrefix: defaultIssuePrefixFromSlug(username),
		})
		if err != nil {
			return fmt.Errorf("create workspace: %w", err)
		}
		if _, err := qtx.CreateMember(ctx, db.CreateMemberParams{
			WorkspaceID: ws.ID,
			UserID:      user.ID,
			Role:        "owner",
		}); err != nil {
			return fmt.Errorf("add owner member: %w", err)
		}
		// A workspace is not usable until its status catalog exists — issues
		// resolve a status on creation. Mirror the real CreateWorkspace handler.
		if err := issuestatus.Ensure(ctx, qtx, ws.ID); err != nil {
			return fmt.Errorf("seed issue statuses: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("look up workspace by slug: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit seed tx: %w", err)
	}
	return nil
}
