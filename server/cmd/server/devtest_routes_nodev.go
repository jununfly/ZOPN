//go:build !zopntest

package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jununfly/zopn/server/internal/handler"
)

// registerDevTestRoutes is the release-build no-op. Without -tags zopntest the
// dev-test handler does not exist and nothing is registered: the route is absent
// from the shipped binary. The parameters are named only to satisfy the call
// site's signature; they are intentionally unused here.
//
// Design: docs/plans/PLAN-dev-test-accounts.md (authority-id plan.dev-test-accounts).
func registerDevTestRoutes(r chi.Router, h *handler.Handler, authRL func(http.Handler) http.Handler) {
}
