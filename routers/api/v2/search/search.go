// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package search contains the boilerplate v2 endpoints for the search API group.
package search

import (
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

// Register adds the search API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
