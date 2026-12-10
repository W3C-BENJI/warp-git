// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package codequality contains the boilerplate v2 endpoints for the codequality API group.
package codequality

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the codequality API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-quality/findings", Endpoints: []string{"codequality.listFindingsForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-quality/findings/{finding_number}", Endpoints: []string{"codequality.getFinding"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-quality/setup", Endpoints: []string{"codequality.getSetup"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/code-quality/setup", Endpoints: []string{"codequality.updateSetup"}},
}

// Register adds the codequality API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
