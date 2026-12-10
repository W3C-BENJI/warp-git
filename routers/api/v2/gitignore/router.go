// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package gitignore contains the boilerplate v2 endpoints for the gitignore API group.
package gitignore

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the gitignore API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/gitignore/templates", Endpoints: []string{"gitignore.getAllTemplates"}},
	{Method: "GET", Path: "/gitignore/templates/{name}", Endpoints: []string{"gitignore.getTemplate"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /gitignore/templates":        listTemplates,
	"GET /gitignore/templates/{name}": getTemplate,
}

// Register adds the gitignore API group routes to the router.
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
