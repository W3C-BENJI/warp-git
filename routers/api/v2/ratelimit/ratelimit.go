// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package ratelimit contains the boilerplate v2 endpoints for the ratelimit API group.
package ratelimit

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the ratelimit API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/rate_limit", Endpoints: []string{"ratelimit.get"}},
}

// Register adds the ratelimit API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
