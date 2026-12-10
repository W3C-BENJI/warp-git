// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package dependabot contains the boilerplate v2 endpoints for the dependabot API group.
package dependabot

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the dependabot API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/enterprises/{enterprise}/dependabot/alerts", Endpoints: []string{"dependabot.listAlertsForEnterprise"}},
	{Method: "GET", Path: "/enterprises/{enterprise}/dependabot/repository-access", Endpoints: []string{"dependabot.repositoryAccessForEnterprise"}},
	{Method: "PATCH", Path: "/enterprises/{enterprise}/dependabot/repository-access", Endpoints: []string{"dependabot.updateRepositoryAccessForEnterprise"}},
	{Method: "PUT", Path: "/enterprises/{enterprise}/dependabot/repository-access/default-level", Endpoints: []string{"dependabot.setRepositoryAccessDefaultLevelForEnterprise"}},
	{Method: "GET", Path: "/orgs/{org}/dependabot/alerts", Endpoints: []string{"dependabot.listAlertsForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/dependabot/repository-access", Endpoints: []string{"dependabot.repositoryAccessForOrg"}},
	{Method: "PATCH", Path: "/orgs/{org}/dependabot/repository-access", Endpoints: []string{"dependabot.updateRepositoryAccessForOrg"}},
	{Method: "PUT", Path: "/orgs/{org}/dependabot/repository-access/default-level", Endpoints: []string{"dependabot.setRepositoryAccessDefaultLevel"}},
	{Method: "GET", Path: "/orgs/{org}/dependabot/secrets", Endpoints: []string{"dependabot.listOrgSecrets"}},
	{Method: "GET", Path: "/orgs/{org}/dependabot/secrets/public-key", Endpoints: []string{"dependabot.getOrgPublicKey"}},
	{Method: "DELETE", Path: "/orgs/{org}/dependabot/secrets/{secret_name}", Endpoints: []string{"dependabot.deleteOrgSecret"}},
	{Method: "GET", Path: "/orgs/{org}/dependabot/secrets/{secret_name}", Endpoints: []string{"dependabot.getOrgSecret"}},
	{Method: "PUT", Path: "/orgs/{org}/dependabot/secrets/{secret_name}", Endpoints: []string{"dependabot.createOrUpdateOrgSecret"}},
	{Method: "GET", Path: "/orgs/{org}/dependabot/secrets/{secret_name}/repositories", Endpoints: []string{"dependabot.listSelectedReposForOrgSecret"}},
	{Method: "PUT", Path: "/orgs/{org}/dependabot/secrets/{secret_name}/repositories", Endpoints: []string{"dependabot.setSelectedReposForOrgSecret"}},
	{Method: "DELETE", Path: "/orgs/{org}/dependabot/secrets/{secret_name}/repositories/{repository_id}", Endpoints: []string{"dependabot.removeSelectedRepoFromOrgSecret"}},
	{Method: "PUT", Path: "/orgs/{org}/dependabot/secrets/{secret_name}/repositories/{repository_id}", Endpoints: []string{"dependabot.addSelectedRepoToOrgSecret"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/dependabot/alerts", Endpoints: []string{"dependabot.listAlertsForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/dependabot/alerts/{alert_number}", Endpoints: []string{"dependabot.getAlert"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/dependabot/alerts/{alert_number}", Endpoints: []string{"dependabot.updateAlert"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/dependabot/runner-settings", Endpoints: []string{"dependabot.getRepositoryRunnerSettings"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/dependabot/runner-settings", Endpoints: []string{"dependabot.setRepositoryRunnerSettings"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/dependabot/secrets", Endpoints: []string{"dependabot.listRepoSecrets"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/dependabot/secrets/public-key", Endpoints: []string{"dependabot.getRepoPublicKey"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/dependabot/secrets/{secret_name}", Endpoints: []string{"dependabot.deleteRepoSecret"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/dependabot/secrets/{secret_name}", Endpoints: []string{"dependabot.getRepoSecret"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/dependabot/secrets/{secret_name}", Endpoints: []string{"dependabot.createOrUpdateRepoSecret"}},
}

// Register adds the dependabot API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
