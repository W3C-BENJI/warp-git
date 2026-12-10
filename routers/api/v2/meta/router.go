// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package meta contains the boilerplate v2 endpoints for the meta API group.
package meta

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the meta API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/", Endpoints: []string{"meta.root"}},
	{Method: "GET", Path: "/meta", Endpoints: []string{"meta.get"}},
	{Method: "GET", Path: "/octocat", Endpoints: []string{"meta.getOctocat"}},
	{Method: "GET", Path: "/versions", Endpoints: []string{"meta.getAllVersions"}},
	{Method: "GET", Path: "/zen", Endpoints: []string{"meta.getZen"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /":         getRoot,
	"GET /meta":     getMeta,
	"GET /octocat":  getOctocat,
	"GET /versions": getVersions,
	"GET /zen":      getZen,
}

// Register adds the meta API group routes to the router.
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
