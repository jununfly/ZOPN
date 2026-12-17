//go:build zopntest

package handler

import (
	"context"
	"testing"
)

// TestResetDevTestAccount proves the three revocation tiers of the "clear test
// data" reset (design plan §4.4 / decision Q13) against the real database:
//
//	(a) business data: the account's workspace is deleted (a fresh one is seeded),
//	    so anything it contained cannot survive;
//	(b) credentials: the account's personal-access-token row is removed;
//	(c) sessions + blocking FKs: the user row is deleted and re-created under a
//	    NEW id, and a reference that would abort the delete unless swept
//	    (workspace_invitation.inviter_id, an ON DELETE NO ACTION FK into a
//	    workspace the account does NOT own) is cleared.
//
// The last case is the regression guard for the reference sweep in
// devtest_reset.go: without it, `DELETE FROM "user"` would fail with an FK
// violation and reset would error.
func TestResetDevTestAccount(t *testing.T) {
	if testHandler == nil || testPool == nil {
		t.Skip("database not available")
	}
	ctx := context.Background()
	const username = "test0"
	email := devTestEmail(username)

	cleanupDevTestData(ctx)
	t.Cleanup(func() { cleanupDevTestData(context.Background()) })

	if err := testHandler.ensureDevTestAccount(ctx, username); err != nil {
		t.Fatalf("seed %s: %v", username, err)
	}
	oldUser, err := testHandler.Queries.GetUserByEmail(ctx, email)
	if err != nil {
		t.Fatalf("get seeded user: %v", err)
	}
	oldID := uuidToString(oldUser.ID)
	oldWs, err := testHandler.Queries.GetWorkspaceBySlug(ctx, username)
	if err != nil {
		t.Fatalf("get seeded workspace: %v", err)
	}
	oldWsID := uuidToString(oldWs.ID)

	// (b) a personal access token for the account.
	if _, err := testPool.Exec(ctx,
		`INSERT INTO personal_access_token (user_id, name, token_hash, token_prefix)
		 VALUES ($1, 'reset-test', $2, 'reset')`,
		oldUser.ID, "reset-test-hash-"+oldID); err != nil {
		t.Fatalf("seed PAT: %v", err)
	}
	// (c) a blocking cross-workspace reference: an invitation SENT BY the account
	// into a workspace it is not a member of (the suite fixture workspace). This
	// survives the account's own workspace deletion, so only the inviter_id sweep
	// in resetDevTestAccount can clear it before the user row is deleted.
	if _, err := testPool.Exec(ctx,
		`INSERT INTO workspace_invitation (workspace_id, inviter_id, invitee_email, role)
		 VALUES ($1, $2, 'reset-invitee@zopn.test', 'member')`,
		testWorkspaceID, oldUser.ID); err != nil {
		t.Fatalf("seed invitation: %v", err)
	}

	if err := testHandler.resetDevTestAccount(ctx, username); err != nil {
		t.Fatalf("reset %s: %v", username, err)
	}

	// (c) old id is gone and a new id exists for the same email.
	if _, err := testHandler.Queries.GetUser(ctx, oldUser.ID); !isNotFound(err) {
		t.Errorf("old user id still resolves: err=%v", err)
	}
	newUser, err := testHandler.Queries.GetUserByEmail(ctx, email)
	if err != nil {
		t.Fatalf("user missing after reset: %v", err)
	}
	if uuidToString(newUser.ID) == oldID {
		t.Errorf("user id unchanged after reset: old id must be replaced to revoke stateless JWTs")
	}

	// (a) the old workspace no longer exists and a fresh one (new id) is seeded.
	var wsStill bool
	if err := testPool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM workspace WHERE id = $1)`, oldWs.ID).Scan(&wsStill); err != nil {
		t.Fatalf("check old workspace: %v", err)
	}
	if wsStill {
		t.Errorf("old workspace still present after reset")
	}
	newWs, err := testHandler.Queries.GetWorkspaceBySlug(ctx, username)
	if err != nil {
		t.Fatalf("fresh workspace (slug %s) missing after reset: %v", username, err)
	}
	if uuidToString(newWs.ID) == oldWsID {
		t.Errorf("workspace id unchanged after reset")
	}

	// (b) credential row removed.
	var patCount int
	if err := testPool.QueryRow(ctx,
		`SELECT count(*) FROM personal_access_token WHERE user_id = $1`, oldUser.ID).Scan(&patCount); err != nil {
		t.Fatalf("count PATs: %v", err)
	}
	if patCount != 0 {
		t.Errorf("PAT not revoked on reset: %d remaining", patCount)
	}

	// (c) blocking invitation reference cleared (would have aborted the delete).
	var invCount int
	if err := testPool.QueryRow(ctx,
		`SELECT count(*) FROM workspace_invitation WHERE inviter_id = $1`, oldUser.ID).Scan(&invCount); err != nil {
		t.Fatalf("count invitations: %v", err)
	}
	if invCount != 0 {
		t.Errorf("workspace_invitation.inviter_id not swept before user delete: %d remaining", invCount)
	}

	// New account owns a fresh, empty workspace with an owner membership.
	var role string
	if err := testPool.QueryRow(ctx,
		`SELECT role FROM member WHERE workspace_id = $1 AND user_id = $2`,
		newWs.ID, newUser.ID).Scan(&role); err != nil {
		t.Fatalf("new owner membership missing: %v", err)
	}
	if role != "owner" {
		t.Errorf("new membership role = %q, want owner", role)
	}

	// Reset is idempotent across repeats.
	if err := testHandler.resetDevTestAccount(ctx, username); err != nil {
		t.Fatalf("second reset (idempotency): %v", err)
	}
}
