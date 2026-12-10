// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package emojis contains the boilerplate v2 endpoints for the emojis API group.
package emojis

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the emojis API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/emojis", Endpoints: []string{"emojis.get"}},
}

// Register adds the emojis API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
