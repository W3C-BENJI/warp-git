// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package oidc contains the boilerplate v2 endpoints for the oidc API group.
package oidc

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the oidc API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/actions/oidc/customization/properties/repo", Endpoints: []string{"oidc.listOidcCustomPropertyInclusionsForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/actions/oidc/customization/properties/repo", Endpoints: []string{"oidc.createOidcCustomPropertyInclusionForOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/actions/oidc/customization/properties/repo/{custom_property_name}", Endpoints: []string{"oidc.deleteOidcCustomPropertyInclusionForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/actions/oidc/customization/sub", Endpoints: []string{"oidc.getOidcCustomSubTemplateForOrg"}},
	{Method: "PUT", Path: "/orgs/{org}/actions/oidc/customization/sub", Endpoints: []string{"oidc.updateOidcCustomSubTemplateForOrg"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/actions/oidc/customization/properties/repo": listCustomPropertyInclusions,
	"GET /orgs/{org}/actions/oidc/customization/sub":             getCustomSubTemplate,
}

// Register adds the oidc API group routes to the router.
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
