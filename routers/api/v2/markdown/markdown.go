// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package markdown contains the boilerplate v2 endpoints for the markdown API group.
package markdown

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the markdown API group.
var Routes = []shared.RESTRoute{
	{Method: "POST", Path: "/markdown", Endpoints: []string{"markdown.render"}},
	{Method: "POST", Path: "/markdown/raw", Endpoints: []string{"markdown.renderRaw"}},
}

// Register adds the markdown API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
