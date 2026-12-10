// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package dependencygraph contains the boilerplate v2 endpoints for the dependencygraph API group.
package dependencygraph

import (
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

// Register adds the dependencygraph API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
