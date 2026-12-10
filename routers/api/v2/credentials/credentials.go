// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package credentials contains the boilerplate v2 endpoints for the credentials API group.
package credentials

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the credentials API group.
var Routes = []shared.RESTRoute{
	{Method: "POST", Path: "/credentials/revoke", Endpoints: []string{"credentials.revoke"}},
}

// Register adds the credentials API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
