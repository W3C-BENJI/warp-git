// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package agentmerge contains the boilerplate v2 endpoints for the agentmerge API group.
package agentmerge

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the agentmerge API group.
var Routes = []shared.RESTRoute{
	{Method: "DELETE", Path: "/agents/repos/{owner}/{repo}/pulls/{pull_number}/agent-merge", Endpoints: []string{"agentmerge.deleteAgentMergeEnrollment"}},
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/pulls/{pull_number}/agent-merge", Endpoints: []string{"agentmerge.getAgentMergeEnrollment"}},
	{Method: "PUT", Path: "/agents/repos/{owner}/{repo}/pulls/{pull_number}/agent-merge", Endpoints: []string{"agentmerge.putAgentMergeEnrollment"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /agents/repos/{owner}/{repo}/pulls/{pull_number}/agent-merge": getAgentMergeEnrollment,
}

// Register adds the agentmerge API group routes to the router.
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
