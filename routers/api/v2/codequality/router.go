// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package codequality contains the v2 endpoints for the codequality API group.
package codequality

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the codequality API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-quality/findings", Endpoints: []string{"codequality.listFindingsForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-quality/findings/{finding_number}", Endpoints: []string{"codequality.getFinding"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-quality/setup", Endpoints: []string{"codequality.getSetup"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/code-quality/setup", Endpoints: []string{"codequality.updateSetup"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /repos/{owner}/{repo}/code-quality/findings":                  listFindings,
	"GET /repos/{owner}/{repo}/code-quality/findings/{finding_number}": getFinding,
	"GET /repos/{owner}/{repo}/code-quality/setup":                     getSetup,
}

// Register adds the codequality API group routes to the router.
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
