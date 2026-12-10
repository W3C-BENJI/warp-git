// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package dependabot contains the boilerplate v2 endpoints for the dependabot API group.
package dependabot

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the dependabot API group.
var Routes = []shared.RESTRoute{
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

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/dependabot/alerts":                          listOrgAlerts,
	"GET /orgs/{org}/dependabot/repository-access":               getOrgRepositoryAccess,
	"GET /orgs/{org}/dependabot/secrets":                         listOrgSecrets,
	"GET /orgs/{org}/dependabot/secrets/{secret_name}":           getOrgSecret,
	"GET /repos/{owner}/{repo}/dependabot/alerts":                listRepoAlerts,
	"GET /repos/{owner}/{repo}/dependabot/alerts/{alert_number}": getRepoAlert,
	"GET /repos/{owner}/{repo}/dependabot/secrets":               listRepoSecrets,
	"GET /repos/{owner}/{repo}/dependabot/runner-settings":       getRepoRunnerSettings,
}

// Register adds the dependabot API group routes to the router.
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
