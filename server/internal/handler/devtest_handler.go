//go:build zopntest

package handler

import (
	"crypto/subtle"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jununfly/zopn/server/internal/auth"
	"github.com/jununfly/zopn/server/internal/logger"
)

// DevTestLoginRequest is the body of POST /auth/dev-test-login. It exists only
// in the -tags zopntest build; the route is not registered in a release build.
type DevTestLoginRequest struct {
	Username  string `json:"username"`   // one of test0..test9
	Password  string `json:"password"`   // compared against the devTestPassword constant
	DeviceKey string `json:"device_key"` // browser localStorage UUID, or CLI daemon_id
	// ClearTestData requests the reset cascade before the session is issued:
	// every built-in test account is reset back to its freshly-seeded state
	// (business data gone, tokens/caches revoked, a NEW user id), see
	// resetDevTestAccounts in devtest_reset.go.
	ClearTestData bool `json:"clear_test_data"`
}

// DevTestLogin authenticates a built-in test account and issues the same session
// (HS256 JWT + zopn_auth/CSRF cookies + optional CloudFront cookies) that the
// production verification-code path does, so everything downstream — web, desktop
// deep link, CLI loopback→PAT — behaves identically once signed in.
//
// It is a dev-only branch:
//   - compiled only under -tags zopntest (primary gate: absent in release binaries);
//   - additionally refused at runtime unless APP_ENV is a dev/test value (defense in
//     depth against a tagged binary being pointed at a production deployment);
//   - never touches the passwordless email-code model and never persists the "test"
//     password; it is compared against a compile-time constant only.
//
// Design: docs/plans/PLAN-dev-test-accounts.md (authority-id plan.dev-test-accounts).
//
// No CSRF is required: like SendCode/VerifyCode this endpoint runs before any
// session cookie exists, so it sits in the unauthenticated quadrant. The real
// gates are (1) build tag, (2) dev env, (3) the constant password, (4) the
// server-side device↔account allowlist.
func (h *Handler) DevTestLogin(w http.ResponseWriter, r *http.Request) {
	// Runtime fallback on top of the build tag. Fail as 404 (not 403) so a
	// mis-deployed tagged binary does not advertise the endpoint's existence.
	if !auth.IsDevEnv(os.Getenv("APP_ENV")) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	var req DevTestLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	username := strings.ToLower(strings.TrimSpace(req.Username))
	if !isDevTestUsername(username) {
		writeError(w, http.StatusBadRequest, "unknown test account")
		return
	}

	// Constant-time compare against the fixed dev password; never a stored hash.
	if subtle.ConstantTimeCompare([]byte(req.Password), []byte(devTestPassword)) != 1 {
		slog.Warn("devtest login rejected: bad password",
			append(logger.RequestAttrs(r), "username", username)...)
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	// Server-side enforcement of the repo allowlist (decision Q4=A): the device
	// must be mapped to this exact username.
	if !devTestDeviceAllowed(strings.TrimSpace(req.DeviceKey), username) {
		slog.Warn("devtest login rejected: device not allowlisted",
			append(logger.RequestAttrs(r), "username", username, "device_key", strings.TrimSpace(req.DeviceKey))...)
		writeError(w, http.StatusForbidden, "device is not allowed to use this test account")
		return
	}

	ctx := r.Context()

	// clear_test_data: reset ALL built-in test accounts back to their freshly
	// seeded state before the session is issued (design plan §4.4, decision Q11).
	// This recreates the requested account with a NEW user id, so the user lookup
	// below runs AFTER the reset and picks up the new identity; a session bound to
	// the previous id is refused.
	if req.ClearTestData {
		if err := h.resetDevTestAccounts(ctx); err != nil {
			slog.Error("devtest login: clear_test_data reset failed",
				append(logger.RequestAttrs(r), "error", err, "username", username)...)
			writeError(w, http.StatusInternalServerError, "failed to reset test data")
			return
		}
		// Defensive: drop any stale session cookie; a fresh one is set below.
		auth.ClearAuthCookies(w)
	}

	// Resolve the test user. Startup normally seeds it; if the account is missing
	// (fresh box, seed not yet run, or the endpoint exercised in isolation) we
	// lazily ensure it so the endpoint is self-sufficient and integration-testable.
	user, err := h.Queries.GetUserByEmail(ctx, devTestEmail(username))
	if isNotFound(err) {
		if seedErr := h.ensureDevTestAccount(ctx, username); seedErr != nil {
			slog.Error("devtest login: lazy seed failed",
				append(logger.RequestAttrs(r), "error", seedErr, "username", username)...)
			writeError(w, http.StatusInternalServerError, "failed to prepare test account")
			return
		}
		user, err = h.Queries.GetUserByEmail(ctx, devTestEmail(username))
		if err != nil {
			slog.Error("devtest login: user still missing after seed",
				append(logger.RequestAttrs(r), "error", err, "username", username)...)
			writeError(w, http.StatusInternalServerError, "failed to load test account")
			return
		}
	} else if err != nil {
		slog.Error("devtest login: user lookup failed",
			append(logger.RequestAttrs(r), "error", err, "username", username)...)
		writeError(w, http.StatusInternalServerError, "failed to load test account")
		return
	}

	tokenString, err := h.issueJWT(user)
	if err != nil {
		slog.Warn("devtest login: token issuance failed",
			append(logger.RequestAttrs(r), "error", err, "username", username)...)
		writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	// Mirror the production login session landing exactly.
	if err := auth.SetAuthCookies(w, tokenString); err != nil {
		slog.Warn("devtest login: failed to set auth cookies", "error", err)
	}
	if h.CFSigner != nil {
		for _, cookie := range h.CFSigner.SignedCookies(time.Now().Add(auth.AuthTokenTTL())) {
			http.SetCookie(w, cookie)
		}
	}

	slog.Info("devtest login", append(logger.RequestAttrs(r), "user_id", uuidToString(user.ID), "username", username)...)
	writeJSON(w, http.StatusOK, LoginResponse{
		Token: tokenString,
		User:  h.userToResponse(user),
	})
}
