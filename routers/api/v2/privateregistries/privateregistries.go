// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package privateregistries contains the boilerplate v2 endpoints for the privateregistries API group.
package privateregistries

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the privateregistries API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/private-registries", Endpoints: []string{"privateregistries.listOrgPrivateRegistries"}},
	{Method: "POST", Path: "/orgs/{org}/private-registries", Endpoints: []string{"privateregistries.createOrgPrivateRegistry"}},
	{Method: "GET", Path: "/orgs/{org}/private-registries/public-key", Endpoints: []string{"privateregistries.getOrgPublicKey"}},
	{Method: "DELETE", Path: "/orgs/{org}/private-registries/{secret_name}", Endpoints: []string{"privateregistries.deleteOrgPrivateRegistry"}},
	{Method: "GET", Path: "/orgs/{org}/private-registries/{secret_name}", Endpoints: []string{"privateregistries.getOrgPrivateRegistry"}},
	{Method: "PATCH", Path: "/orgs/{org}/private-registries/{secret_name}", Endpoints: []string{"privateregistries.updateOrgPrivateRegistry"}},
}

// Register adds the privateregistries API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
