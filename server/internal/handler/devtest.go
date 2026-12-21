//go:build zopntest

// Devtest skeleton — the dev/test-build-only test-account mechanism.
//
// Every symbol in this file, and in its devtest_*.go siblings, is compiled ONLY
// when the binary is built with `-tags zopntest`. A release build
// (`go build ./cmd/server`, no tag) excludes the whole file: the constants here,
// the embedded device allowlist, the account seed routine, the
// /auth/dev-test-login route and the reset cascade simply do not exist in the
// shipped artifact. There is no runtime kill-switch to forget to turn off — the
// code is not present to run.
//
// The production account model is unaffected and stays passwordless (email +
// 6-digit verification code). The `test` password below lives only in this
// tag-gated branch and is never persisted.
//
// Design: docs/plans/PLAN-dev-test-accounts.md (authority-id plan.dev-test-accounts).
package handler

// devTestPassword is the single shared password for every built-in test
// account. It is a compile-time constant inside the tag-gated branch only and
// is compared against the request body in the dev login handler; it is never
// written to the database.
const devTestPassword = "test"

// devTestEmailDomain is a non-routable RFC 2606 reserved domain used to key the
// test accounts in the users table (which is email-primary). Keeping them under
// a reserved domain isolates them from real users and lets the reset cascade
// target them by email suffix.
const devTestEmailDomain = "zopn.test"

// devTestWorkspaceName is the owner workspace seeded for each test account, so
// that logging in drops the user straight into a usable workspace instead of
// the create-workspace onboarding flow.
const devTestWorkspaceName = "test"

// devTestUsernames are the fixed test accounts test0 … test9. The device
// allowlist maps device_id to a subset of these usernames (not emails).
var devTestUsernames = []string{
	"test0", "test1", "test2", "test3", "test4",
	"test5", "test6", "test7", "test8", "test9",
}

// isDevTestUsername reports whether username is one of the built-in test
// accounts. Callers must pass a lowercased, trimmed value.
func isDevTestUsername(username string) bool {
	for _, u := range devTestUsernames {
		if u == username {
			return true
		}
	}
	return false
}

// devTestEmail maps a test username (e.g. "test3") to its email key in the users
// table (e.g. "test3@zopn.test").
func devTestEmail(username string) string {
	return username + "@" + devTestEmailDomain
}
