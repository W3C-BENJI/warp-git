// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package privateregistries contains the boilerplate v2 endpoints for the privateregistries API group.
package privateregistries

import (
	"net/http"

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

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/private-registries":               listOrgPrivateRegistries,
	"GET /orgs/{org}/private-registries/public-key":    getOrgPublicKey,
	"GET /orgs/{org}/private-registries/{secret_name}": getOrgPrivateRegistry,
}

// Register adds the privateregistries API group routes to the router.
func Register(m *web.Router) {
	pending := make([]shared.RESTRoute, 0, len(Routes))
	for _, route := range Routes {
		if handler, ok := implemented[route.Method+" "+route.Path]; ok {
			m.Methods(route.Method, route.Path, handler)
			continue
		}
		pending = append(pending, route)
	}
	shared.Register(m, pending)
}
