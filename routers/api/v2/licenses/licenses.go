// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package licenses contains the boilerplate v2 endpoints for the licenses API group.
package licenses

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the licenses API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/licenses", Endpoints: []string{"licenses.getAllCommonlyUsed"}},
	{Method: "GET", Path: "/licenses/{license}", Endpoints: []string{"licenses.get"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/license", Endpoints: []string{"licenses.getForRepo"}},
}

// Register adds the licenses API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
