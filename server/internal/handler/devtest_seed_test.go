//go:build zopntest

package handler

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// The allowlist parser and the username/email helpers are pure, so they run
// without a database. The seed test needs the shared handler test DB and skips
// when it is not reachable (TestMain exits the package when no DB is present).

func TestParseDevTestAllowlist_valid(t *testing.T) {
	raw := []byte("allowlist:\n" +
		"  \"dev-a\": [test0, test1]\n" +
		"  \"dev-b\": [test9]\n")
	a, err := parseDevTestAllowlist(raw)
	if err != nil {
		t.Fatalf("parse valid allowlist: unexpected error: %v", err)
	}
	if !a.allows("dev-a", "test0") || !a.allows("dev-a", "test1") {
		t.Errorf("dev-a should allow test0 and test1")
	}
	if a.allows("dev-a", "test9") {
		t.Errorf("dev-a must not allow test9 (one-to-many, not shared)")
	}
	if !a.allows("dev-b", "test9") {
		t.Errorf("dev-b should allow test9")
	}
	if a.allows("unknown-device", "test0") {
		t.Errorf("device not in allowlist must be denied")
	}
	if a.allows("", "test0") {
		t.Errorf("empty device key must be denied")
	}
	// Case-insensitive username on lookup (request path normalizes anyway).
	if !a.allows("dev-a", "TEST0") {
		t.Errorf("username comparison should be case-insensitive")
	}
}

func TestParseDevTestAllowlist_rejects(t *testing.T) {
	cases := map[string]string{
		"unknown account":     "allowlist:\n  \"dev-a\": [test0, testA]\n",
		"empty username list": "allowlist:\n  \"dev-a\": []\n",
		"empty device id":     "allowlist:\n  \"   \": [test0]\n",
		"not a mapping":       "allowlist: 5\n",
	}
	for name, yamlBody := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := parseDevTestAllowlist([]byte(yamlBody)); err == nil {
				t.Fatalf("expected error for %q, got nil", yamlBody)
			}
		})
	}
}

// The embedded testallowlist.yaml shipped in the repo must itself load cleanly,
// or every -tags zopntest build panics at init.
func TestParseDevTestAllowlist_embeddedIsValid(t *testing.T) {
	if _, err := parseDevTestAllowlist(devTestAllowlistYAML); err != nil {
		t.Fatalf("embedded testallowlist.yaml is invalid: %v", err)
	}
}

// ZOPN_TEST_ALLOWLIST, when set, takes priority over the embedded template: the
// on-disk file is the active allowlist. This is the long-lived-test-box path.
func TestLoadDevTestAllowlist_diskOverride(t *testing.T) {
	p := filepath.Join(t.TempDir(), "allow.yaml")
	body := "allowlist:\n  \"disk-device\": [test0, test3]\n"
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatalf("write temp allowlist: %v", err)
	}
	t.Setenv(devTestAllowlistEnvVar, p)
	a := loadDevTestAllowlist()
	if !a.allows("disk-device", "test0") || !a.allows("disk-device", "test3") {
		t.Errorf("disk allowlist should grant test0/test3 to disk-device")
	}
	if a.allows("disk-device", "test9") {
		t.Errorf("disk allowlist must not grant test9")
	}
	// The embedded fixture device must NOT be active when a disk override is set,
	// proving disk fully replaces the template (not merged).
	if a.allows("00000000-0000-4000-8000-0000000000a1", "test0") {
		t.Errorf("embedded fixture device must not resolve when a disk override is active")
	}
}

// Unset/blank ZOPN_TEST_ALLOWLIST falls back to the embedded template, so a plain
// `make api-dev` works with zero config.
func TestLoadDevTestAllowlist_fallsBackToEmbed(t *testing.T) {
	t.Setenv(devTestAllowlistEnvVar, "")
	a := loadDevTestAllowlist()
	if !a.allows("00000000-0000-4000-8000-0000000000a1", "test0") {
		t.Errorf("fallback should use the embedded template (fixture device test0 must be allowed)")
	}
}

// A set-but-unreadable path is a hard configuration error (panic), NOT a silent
// fallback to the template — an operator who pointed at a path must never get a
// different, checked-in allowlist.
func TestLoadDevTestAllowlist_badPathPanics(t *testing.T) {
	t.Setenv(devTestAllowlistEnvVar, filepath.Join(t.TempDir(), "does-not-exist.yaml"))
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic on unreadable ZOPN_TEST_ALLOWLIST path, recovered nil")
		}
	}()
	_ = loadDevTestAllowlist()
}

func TestDevTestHelpers(t *testing.T) {
	if got := devTestEmail("test3"); got != "test3@zopn.test" {
		t.Errorf("devTestEmail(test3) = %q, want test3@zopn.test", got)
	}
	if !isDevTestUsername("test0") || !isDevTestUsername("test9") {
		t.Errorf("test0 and test9 must be valid test usernames")
	}
	for _, bad := range []string{"test10", "admin", "", "test"} {
		if isDevTestUsername(bad) {
			t.Errorf("isDevTestUsername(%q) = true, want false", bad)
		}
	}
}

func TestEnsureDevTestAccounts(t *testing.T) {
	if testHandler == nil || testPool == nil {
		t.Skip("database not available")
	}
	ctx := context.Background()
	cleanupDevTestData(ctx)
	t.Cleanup(func() { cleanupDevTestData(context.Background()) })

	// Seed, then seed again: the second pass must be a no-op error-wise
	// (idempotent across restarts).
	if err := testHandler.ensureDevTestAccounts(ctx); err != nil {
		t.Fatalf("first ensureDevTestAccounts: %v", err)
	}
	if err := testHandler.ensureDevTestAccounts(ctx); err != nil {
		t.Fatalf("second (idempotent) ensureDevTestAccounts: %v", err)
	}

	for _, username := range devTestUsernames {
		user, err := testHandler.Queries.GetUserByEmail(ctx, devTestEmail(username))
		if err != nil {
			t.Errorf("%s: user not found after seed: %v", username, err)
			continue
		}
		ws, err := testHandler.Queries.GetWorkspaceBySlug(ctx, username)
		if err != nil {
			t.Errorf("%s: owner workspace (slug=%s) not found after seed: %v", username, username, err)
			continue
		}
		var role string
		if err := testPool.QueryRow(ctx,
			`SELECT role FROM member WHERE workspace_id = $1 AND user_id = $2`,
			ws.ID, user.ID).Scan(&role); err != nil {
			t.Errorf("%s: owner membership row missing: %v", username, err)
			continue
		}
		if role != "owner" {
			t.Errorf("%s: membership role = %q, want owner", username, role)
		}
	}
}

// cleanupDevTestData removes every trace of the test accounts so the suite stays
// hermetic regardless of run order or a leftover from a previous manual seed.
// There are no foreign keys, so deleting in any order is safe.
func cleanupDevTestData(ctx context.Context) {
	_, _ = testPool.Exec(ctx,
		`DELETE FROM workspace_invitation
		 WHERE inviter_id IN (SELECT id FROM "user" WHERE email LIKE $1)
		    OR invitee_user_id IN (SELECT id FROM "user" WHERE email LIKE $1)`,
		"%@"+devTestEmailDomain)
	_, _ = testPool.Exec(ctx,
		`DELETE FROM member WHERE user_id IN (SELECT id FROM "user" WHERE email LIKE $1)`,
		"%@"+devTestEmailDomain)
	_, _ = testPool.Exec(ctx, `DELETE FROM workspace WHERE slug = ANY($1)`, devTestUsernames)
	_, _ = testPool.Exec(ctx,
		`DELETE FROM "user" WHERE email LIKE $1`, "%@"+devTestEmailDomain)
}
