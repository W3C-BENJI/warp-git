// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package gitignore contains the boilerplate v2 endpoints for the gitignore API group.
package gitignore

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the gitignore API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/gitignore/templates", Endpoints: []string{"gitignore.getAllTemplates"}},
	{Method: "GET", Path: "/gitignore/templates/{name}", Endpoints: []string{"gitignore.getTemplate"}},
}

// Register adds the gitignore API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
