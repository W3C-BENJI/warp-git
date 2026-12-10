// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package auth contains the boilerplate v2 endpoints for the auth API group.
package auth

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the auth API group.
var Routes = []shared.RESTRoute{
	{Method: "POST", Path: "/auth/login", Endpoints: []string{"auth.login"}},
	{Method: "POST", Path: "/auth/logout", Endpoints: []string{"auth.logout"}},
	{Method: "POST", Path: "/auth/refresh", Endpoints: []string{"auth.refresh"}},
	{Method: "POST", Path: "/auth/setup-git", Endpoints: []string{"auth.setupGit"}},
	{Method: "GET", Path: "/auth/status", Endpoints: []string{"auth.status"}},
	{Method: "POST", Path: "/auth/switch", Endpoints: []string{"auth.switch"}},
	{Method: "GET", Path: "/auth/token", Endpoints: []string{"auth.token"}},
}

// Register adds the auth API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
