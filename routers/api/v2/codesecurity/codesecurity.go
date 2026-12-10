// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package codesecurity contains the boilerplate v2 endpoints for the codesecurity API group.
package codesecurity

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the codesecurity API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/enterprises/{enterprise}/code-security/configurations", Endpoints: []string{"codesecurity.getConfigurationsForEnterprise"}},
	{Method: "POST", Path: "/enterprises/{enterprise}/code-security/configurations", Endpoints: []string{"codesecurity.createConfigurationForEnterprise"}},
	{Method: "GET", Path: "/enterprises/{enterprise}/code-security/configurations/defaults", Endpoints: []string{"codesecurity.getDefaultConfigurationsForEnterprise"}},
	{Method: "DELETE", Path: "/enterprises/{enterprise}/code-security/configurations/{configuration_id}", Endpoints: []string{"codesecurity.deleteConfigurationForEnterprise"}},
	{Method: "GET", Path: "/enterprises/{enterprise}/code-security/configurations/{configuration_id}", Endpoints: []string{"codesecurity.getSingleConfigurationForEnterprise"}},
	{Method: "PATCH", Path: "/enterprises/{enterprise}/code-security/configurations/{configuration_id}", Endpoints: []string{"codesecurity.updateEnterpriseConfiguration"}},
	{Method: "POST", Path: "/enterprises/{enterprise}/code-security/configurations/{configuration_id}/attach", Endpoints: []string{"codesecurity.attachEnterpriseConfiguration"}},
	{Method: "PUT", Path: "/enterprises/{enterprise}/code-security/configurations/{configuration_id}/defaults", Endpoints: []string{"codesecurity.setConfigurationAsDefaultForEnterprise"}},
	{Method: "GET", Path: "/enterprises/{enterprise}/code-security/configurations/{configuration_id}/repositories", Endpoints: []string{"codesecurity.getRepositoriesForEnterpriseConfiguration"}},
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

// Register adds the codesecurity API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
