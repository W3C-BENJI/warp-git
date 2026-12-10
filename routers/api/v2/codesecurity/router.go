// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package codesecurity contains the v2 endpoints for the codesecurity API group.
package codesecurity

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the codesecurity API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/code-security/configurations", Endpoints: []string{"codesecurity.getConfigurationsForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/code-security/configurations", Endpoints: []string{"codesecurity.createConfiguration"}},
	{Method: "GET", Path: "/orgs/{org}/code-security/configurations/defaults", Endpoints: []string{"codesecurity.getDefaultConfigurations"}},
	{Method: "DELETE", Path: "/orgs/{org}/code-security/configurations/detach", Endpoints: []string{"codesecurity.detachConfiguration"}},
	{Method: "DELETE", Path: "/orgs/{org}/code-security/configurations/{configuration_id}", Endpoints: []string{"codesecurity.deleteConfiguration"}},
	{Method: "GET", Path: "/orgs/{org}/code-security/configurations/{configuration_id}", Endpoints: []string{"codesecurity.getConfiguration"}},
	{Method: "PATCH", Path: "/orgs/{org}/code-security/configurations/{configuration_id}", Endpoints: []string{"codesecurity.updateConfiguration"}},
	{Method: "POST", Path: "/orgs/{org}/code-security/configurations/{configuration_id}/attach", Endpoints: []string{"codesecurity.attachConfiguration"}},
	{Method: "PUT", Path: "/orgs/{org}/code-security/configurations/{configuration_id}/defaults", Endpoints: []string{"codesecurity.setConfigurationAsDefault"}},
	{Method: "GET", Path: "/orgs/{org}/code-security/configurations/{configuration_id}/repositories", Endpoints: []string{"codesecurity.getRepositoriesForConfiguration"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-security-configuration", Endpoints: []string{"codesecurity.getConfigurationForRepository"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/code-security/configurations":                                 listConfigurationsForOrg,
	"GET /orgs/{org}/code-security/configurations/defaults":                        getDefaultConfigurations,
	"GET /orgs/{org}/code-security/configurations/{configuration_id}":              getConfiguration,
	"GET /orgs/{org}/code-security/configurations/{configuration_id}/repositories": listRepositoriesForConfiguration,
	"GET /repos/{owner}/{repo}/code-security-configuration":                        getConfigurationForRepository,
}

// Register adds the codesecurity API group routes to the router.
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
