// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package oidc contains the boilerplate v2 endpoints for the oidc API group.
package oidc

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the oidc API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/enterprises/{enterprise}/actions/oidc/customization/properties/repo", Endpoints: []string{"oidc.listOidcCustomPropertyInclusionsForEnterprise"}},
	{Method: "POST", Path: "/enterprises/{enterprise}/actions/oidc/customization/properties/repo", Endpoints: []string{"oidc.createOidcCustomPropertyInclusionForEnterprise"}},
	{Method: "DELETE", Path: "/enterprises/{enterprise}/actions/oidc/customization/properties/repo/{custom_property_name}", Endpoints: []string{"oidc.deleteOidcCustomPropertyInclusionForEnterprise"}},
	{Method: "GET", Path: "/orgs/{org}/actions/oidc/customization/properties/repo", Endpoints: []string{"oidc.listOidcCustomPropertyInclusionsForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/actions/oidc/customization/properties/repo", Endpoints: []string{"oidc.createOidcCustomPropertyInclusionForOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/actions/oidc/customization/properties/repo/{custom_property_name}", Endpoints: []string{"oidc.deleteOidcCustomPropertyInclusionForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/actions/oidc/customization/sub", Endpoints: []string{"oidc.getOidcCustomSubTemplateForOrg"}},
	{Method: "PUT", Path: "/orgs/{org}/actions/oidc/customization/sub", Endpoints: []string{"oidc.updateOidcCustomSubTemplateForOrg"}},
}

// Register adds the oidc API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
