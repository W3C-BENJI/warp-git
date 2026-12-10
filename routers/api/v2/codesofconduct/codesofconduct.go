// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package codesofconduct contains the boilerplate v2 endpoints for the codesofconduct API group.
package codesofconduct

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the codesofconduct API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/codes_of_conduct", Endpoints: []string{"codesofconduct.getAllCodesOfConduct"}},
	{Method: "GET", Path: "/codes_of_conduct/{key}", Endpoints: []string{"codesofconduct.getConductCode"}},
}

// Register adds the codesofconduct API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
