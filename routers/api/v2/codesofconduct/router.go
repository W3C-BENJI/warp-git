// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package codesofconduct contains the boilerplate v2 endpoints for the codesofconduct API group.
package codesofconduct

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the codesofconduct API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/codes_of_conduct", Endpoints: []string{"codesofconduct.getAllCodesOfConduct"}},
	{Method: "GET", Path: "/codes_of_conduct/{key}", Endpoints: []string{"codesofconduct.getConductCode"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /codes_of_conduct":       listCodesOfConduct,
	"GET /codes_of_conduct/{key}": getCodeOfConduct,
}

// Register adds the codesofconduct API group routes to the router.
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
