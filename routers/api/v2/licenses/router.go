// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package licenses contains the v2 endpoints for the licenses API group.
package licenses

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the licenses API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/licenses", Endpoints: []string{"licenses.getAllCommonlyUsed"}},
	{Method: "GET", Path: "/licenses/{license}", Endpoints: []string{"licenses.get"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/license", Endpoints: []string{"licenses.getForRepo"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /licenses":                     getAllCommonlyUsed,
	"GET /licenses/{license}":           getLicense,
	"GET /repos/{owner}/{repo}/license": getLicenseForRepo,
}

// Register adds the licenses API group routes to the router.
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
