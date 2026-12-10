// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package dependencygraph contains the boilerplate v2 endpoints for the dependencygraph API group.
package dependencygraph

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the dependencygraph API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/repos/{owner}/{repo}/dependency-graph/compare/{basehead}", Endpoints: []string{"dependencygraph.diffRange"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/dependency-graph/sbom", Endpoints: []string{"dependencygraph.exportSbom"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/dependency-graph/sbom/fetch-report/{sbom_uuid}", Endpoints: []string{"dependencygraph.fetchSbomReport"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/dependency-graph/sbom/generate-report", Endpoints: []string{"dependencygraph.generateSbomReport"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/dependency-graph/snapshots", Endpoints: []string{"dependencygraph.createRepositorySnapshot"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /repos/{owner}/{repo}/dependency-graph/compare/{basehead}":            diffRange,
	"GET /repos/{owner}/{repo}/dependency-graph/sbom":                          exportSbom,
	"GET /repos/{owner}/{repo}/dependency-graph/sbom/fetch-report/{sbom_uuid}": fetchSbomReport,
	"GET /repos/{owner}/{repo}/dependency-graph/sbom/generate-report":          generateSbomReport,
}

// Register adds the dependencygraph API group routes to the router.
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
