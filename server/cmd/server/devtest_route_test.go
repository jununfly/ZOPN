//go:build zopntest

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jununfly/zopn/server/internal/analytics"
	"github.com/jununfly/zopn/server/internal/events"
	"github.com/jununfly/zopn/server/internal/realtime"
)

// devTestAllowlistedDevice is the test-fixture device_id in the embedded
// testallowlist.yaml (mapped to [test0, test1]), so the e2e login can satisfy the
// server-side allowlist deterministically and still prove a deny for test9.
const devTestAllowlistedDevice = "00000000-0000-4000-8000-0000000000a1"

func newDevTestRouter(t *testing.T) chi.Router {
	t.Helper()
	if testPool == nil {
		t.Skip("database not available")
	}
	router, _ := NewRouterWithOptions(testPool, realtime.NewHub(), events.New(), analytics.NoopClient{}, nil, RouterOptions{})
	return router
}

func devTestCleanup() {
	_, _ = testPool.Exec(context.Background(), `DELETE FROM "user" WHERE email LIKE '%@zopn.test'`)
	_, _ = testPool.Exec(context.Background(), `DELETE FROM workspace WHERE slug IN ('test0','test1','test2','test3','test4','test5','test6','test7','test8','test9')`)
}

func postDevTestLogin(t *testing.T, r chi.Router, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/auth/dev-test-login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// TestDevTestRouteRegistered proves the route exists in a -tags zopntest build,
// independent of APP_ENV (registration is compile-time, not runtime).
func TestDevTestRouteRegistered(t *testing.T) {
	r := newDevTestRouter(t)
	var found bool
	if err := chi.Walk(r, func(method, pattern string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if method == http.MethodPost && pattern == "/auth/dev-test-login" {
			found = true
		}
		return nil
	}); err != nil {
		t.Fatalf("walk router: %v", err)
	}
	if !found {
		t.Fatal("POST /auth/dev-test-login not registered under -tags zopntest")
	}
}

// TestDevTestLoginEndToEnd drives the full router: the success path issues a real
// session, and the reject paths return the intended statuses.
func TestDevTestLoginEndToEnd(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	r := newDevTestRouter(t)
	devTestCleanup()
	t.Cleanup(devTestCleanup)

	// Success: allowlisted device + correct password + valid account.
	rec := postDevTestLogin(t, r, `{"username":"test0","password":"test","device_key":"`+devTestAllowlistedDevice+`","clear_test_data":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("login: got %d, body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Set-Cookie"), "zopn_auth=") {
		t.Errorf("expected zopn_auth cookie; got %q", rec.Header().Get("Set-Cookie"))
	}
	var lr struct {
		Token string `json:"token"`
		User  struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &lr); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if lr.Token == "" {
		t.Errorf("empty token in response")
	}
	if lr.User.Email != "test0@zopn.test" {
		t.Errorf("user.email = %q, want test0@zopn.test", lr.User.Email)
	}

	// Wrong password → 401.
	if c := postDevTestLogin(t, r, `{"username":"test1","password":"nope","device_key":"`+devTestAllowlistedDevice+`"}`).Code; c != http.StatusUnauthorized {
		t.Errorf("bad password: got %d, want 401", c)
	}
	// Device not mapped to test9 (only test0/test1 for this device) → 403.
	if c := postDevTestLogin(t, r, `{"username":"test9","password":"test","device_key":"`+devTestAllowlistedDevice+`"}`).Code; c != http.StatusForbidden {
		t.Errorf("disallowed device: got %d, want 403", c)
	}
	// Unknown account → 400.
	if c := postDevTestLogin(t, r, `{"username":"root","password":"test","device_key":"`+devTestAllowlistedDevice+`"}`).Code; c != http.StatusBadRequest {
		t.Errorf("unknown account: got %d, want 400", c)
	}
}

// TestDevTestLoginProductionEnv404 shows the runtime fallback: a tagged binary
// pointed at a production APP_ENV refuses the endpoint as if it did not exist.
func TestDevTestLoginProductionEnv404(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	r := newDevTestRouter(t)
	rec := postDevTestLogin(t, r, `{"username":"test0","password":"test","device_key":"`+devTestAllowlistedDevice+`"}`)
	if rec.Code != http.StatusNotFound {
		t.Errorf("production env: got %d, want 404", rec.Code)
	}
}
