//go:build zopntest

package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jununfly/zopn/server/internal/handler"
)

// registerDevTestRoutes wires the dev-only test-account login. This file is
// compiled ONLY with -tags zopntest, so a release build gets the no-op sibling
// (devtest_routes_nodev.go) instead and the /auth/dev-test-login route simply is
// not registered. The handler itself (handler.DevTestLogin) is likewise absent
// from a release build.
//
// Design: docs/plans/PLAN-dev-test-accounts.md (authority-id plan.dev-test-accounts).
func registerDevTestRoutes(r chi.Router, h *handler.Handler, authRL func(http.Handler) http.Handler) {
	r.With(authRL).Post("/auth/dev-test-login", h.DevTestLogin)
}
