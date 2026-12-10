// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package gists contains the v2 endpoints for the gists API group.
package gists

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the gists API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/gists", Endpoints: []string{"gists.list"}},
	{Method: "POST", Path: "/gists", Endpoints: []string{"gists.create"}},
	{Method: "GET", Path: "/gists/public", Endpoints: []string{"gists.listPublic"}},
	{Method: "GET", Path: "/gists/starred", Endpoints: []string{"gists.listStarred"}},
	{Method: "DELETE", Path: "/gists/{gist_id}", Endpoints: []string{"gists.delete"}},
	{Method: "GET", Path: "/gists/{gist_id}", Endpoints: []string{"gists.get"}},
	{Method: "PATCH", Path: "/gists/{gist_id}", Endpoints: []string{"gists.update"}},
	{Method: "GET", Path: "/gists/{gist_id}/comments", Endpoints: []string{"gists.listComments"}},
	{Method: "POST", Path: "/gists/{gist_id}/comments", Endpoints: []string{"gists.createComment"}},
	{Method: "DELETE", Path: "/gists/{gist_id}/comments/{comment_id}", Endpoints: []string{"gists.deleteComment"}},
	{Method: "GET", Path: "/gists/{gist_id}/comments/{comment_id}", Endpoints: []string{"gists.getComment"}},
	{Method: "PATCH", Path: "/gists/{gist_id}/comments/{comment_id}", Endpoints: []string{"gists.updateComment"}},
	{Method: "GET", Path: "/gists/{gist_id}/commits", Endpoints: []string{"gists.listCommits"}},
	{Method: "GET", Path: "/gists/{gist_id}/forks", Endpoints: []string{"gists.listForks"}},
	{Method: "POST", Path: "/gists/{gist_id}/forks", Endpoints: []string{"gists.fork"}},
	{Method: "DELETE", Path: "/gists/{gist_id}/star", Endpoints: []string{"gists.unstar"}},
	{Method: "GET", Path: "/gists/{gist_id}/star", Endpoints: []string{"gists.checkIsStarred"}},
	{Method: "PUT", Path: "/gists/{gist_id}/star", Endpoints: []string{"gists.star"}},
	{Method: "GET", Path: "/gists/{gist_id}/{sha}", Endpoints: []string{"gists.getRevision"}},
	{Method: "GET", Path: "/users/{username}/gists", Endpoints: []string{"gists.listForUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep the
// shared echo response until their handler is written.
var implemented = map[string]http.HandlerFunc{
	"GET /gists":                                 listGists,
	"GET /gists/public":                          listPublicGists,
	"GET /gists/starred":                         listStarredGists,
	"GET /gists/{gist_id}":                       getGist,
	"GET /gists/{gist_id}/comments":              listGistComments,
	"GET /gists/{gist_id}/comments/{comment_id}": getGistComment,
	"GET /gists/{gist_id}/commits":               listGistCommits,
	"GET /users/{username}/gists":                listGistsForUser,
}

// Register adds the gists API group routes to the router.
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
