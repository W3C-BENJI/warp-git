// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package auth contains the v2 endpoints for the auth API group.
package auth

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

var Routes = []shared.RESTRoute{
	{Method: "POST", Path: "/auth/login", Endpoints: []string{"auth.login"}},
	{Method: "POST", Path: "/auth/logout", Endpoints: []string{"auth.logout"}},
	{Method: "POST", Path: "/auth/refresh", Endpoints: []string{"auth.refresh"}},
	{Method: "POST", Path: "/auth/setup-git", Endpoints: []string{"auth.setupGit"}},
	{Method: "GET", Path: "/auth/status", Endpoints: []string{"auth.status"}},
	{Method: "POST", Path: "/auth/switch", Endpoints: []string{"auth.switch"}},
	{Method: "GET", Path: "/auth/token", Endpoints: []string{"auth.token"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /auth/status": getStatus,
	"GET /auth/token":  getToken,
}

// Register adds the auth API group routes to the router.
func Register(m *web.Router) {
	pending := make([]shared.RESTRoute, 0, len(Routes))
	for _, route := range Routes {
		if handler, ok := implemented[route.Method+" "+route.Path]; ok {
			m.Methods(route.Method, route.Path, handler)
			continue
		}
		pending = append(pending, route)
	}
	shared.Register(m, pending)
}
