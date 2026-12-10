// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package git contains the boilerplate v2 endpoints for the git API group.
package git

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the git API group.
var Routes = []shared.RESTRoute{
	{Method: "POST", Path: "/repos/{owner}/{repo}/git/blobs", Endpoints: []string{"git.createBlob"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/git/blobs/{file_sha}", Endpoints: []string{"git.getBlob"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/git/commits", Endpoints: []string{"git.createCommit"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/git/commits/{commit_sha}", Endpoints: []string{"git.getCommit"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/git/matching-refs/{ref}", Endpoints: []string{"git.listMatchingRefs"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/git/ref/{ref}", Endpoints: []string{"git.getRef"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/git/refs", Endpoints: []string{"git.createRef"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/git/refs/{ref}", Endpoints: []string{"git.deleteRef"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/git/refs/{ref}", Endpoints: []string{"git.updateRef"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/git/tags", Endpoints: []string{"git.createTag"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/git/tags/{tag_sha}", Endpoints: []string{"git.getTag"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/git/trees", Endpoints: []string{"git.createTree"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/git/trees/{tree_sha}", Endpoints: []string{"git.getTree"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /repos/{owner}/{repo}/git/blobs/{file_sha}":     getBlob,
	"GET /repos/{owner}/{repo}/git/commits/{commit_sha}": getCommit,
	"GET /repos/{owner}/{repo}/git/matching-refs/{ref}":  listMatchingRefs,
	"GET /repos/{owner}/{repo}/git/ref/{ref}":            getRef,
	"GET /repos/{owner}/{repo}/git/tags/{tag_sha}":       getTag,
	"GET /repos/{owner}/{repo}/git/trees/{tree_sha}":     getTree,
}

// Register adds the git API group routes to the router.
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
