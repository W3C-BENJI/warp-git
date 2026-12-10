// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package search contains the v2 endpoints for the search API group.
package search

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the search API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/search/code", Endpoints: []string{"search.code"}},
	{Method: "GET", Path: "/search/commits", Endpoints: []string{"search.commits"}},
	{Method: "GET", Path: "/search/issues", Endpoints: []string{"search.issuesAndPullRequests"}},
	{Method: "GET", Path: "/search/labels", Endpoints: []string{"search.labels"}},
	{Method: "GET", Path: "/search/repositories", Endpoints: []string{"search.repos"}},
	{Method: "GET", Path: "/search/topics", Endpoints: []string{"search.topics"}},
	{Method: "GET", Path: "/search/users", Endpoints: []string{"search.users"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /search/code":         searchCode,
	"GET /search/commits":      searchCommits,
	"GET /search/issues":       searchIssues,
	"GET /search/labels":       searchLabels,
	"GET /search/repositories": searchRepositories,
	"GET /search/topics":       searchTopics,
	"GET /search/users":        searchUsers,
}

// Register adds the search API group routes to the router.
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
