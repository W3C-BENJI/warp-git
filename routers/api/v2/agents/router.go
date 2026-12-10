// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package agents contains the boilerplate v2 endpoints for the agents API group.
package agents

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the agents API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/agents/secrets", Endpoints: []string{"agents.listOrgSecrets"}},
	{Method: "GET", Path: "/orgs/{org}/agents/secrets/public-key", Endpoints: []string{"agents.getOrgPublicKey"}},
	{Method: "DELETE", Path: "/orgs/{org}/agents/secrets/{secret_name}", Endpoints: []string{"agents.deleteOrgSecret"}},
	{Method: "GET", Path: "/orgs/{org}/agents/secrets/{secret_name}", Endpoints: []string{"agents.getOrgSecret"}},
	{Method: "PUT", Path: "/orgs/{org}/agents/secrets/{secret_name}", Endpoints: []string{"agents.createOrUpdateOrgSecret"}},
	{Method: "GET", Path: "/orgs/{org}/agents/secrets/{secret_name}/repositories", Endpoints: []string{"agents.listSelectedReposForOrgSecret"}},
	{Method: "PUT", Path: "/orgs/{org}/agents/secrets/{secret_name}/repositories", Endpoints: []string{"agents.setSelectedReposForOrgSecret"}},
	{Method: "DELETE", Path: "/orgs/{org}/agents/secrets/{secret_name}/repositories/{repository_id}", Endpoints: []string{"agents.removeSelectedRepoFromOrgSecret"}},
	{Method: "PUT", Path: "/orgs/{org}/agents/secrets/{secret_name}/repositories/{repository_id}", Endpoints: []string{"agents.addSelectedRepoToOrgSecret"}},
	{Method: "GET", Path: "/orgs/{org}/agents/variables", Endpoints: []string{"agents.listOrgVariables"}},
	{Method: "POST", Path: "/orgs/{org}/agents/variables", Endpoints: []string{"agents.createOrgVariable"}},
	{Method: "DELETE", Path: "/orgs/{org}/agents/variables/{name}", Endpoints: []string{"agents.deleteOrgVariable"}},
	{Method: "GET", Path: "/orgs/{org}/agents/variables/{name}", Endpoints: []string{"agents.getOrgVariable"}},
	{Method: "PATCH", Path: "/orgs/{org}/agents/variables/{name}", Endpoints: []string{"agents.updateOrgVariable"}},
	{Method: "GET", Path: "/orgs/{org}/agents/variables/{name}/repositories", Endpoints: []string{"agents.listSelectedReposForOrgVariable"}},
	{Method: "PUT", Path: "/orgs/{org}/agents/variables/{name}/repositories", Endpoints: []string{"agents.setSelectedReposForOrgVariable"}},
	{Method: "DELETE", Path: "/orgs/{org}/agents/variables/{name}/repositories/{repository_id}", Endpoints: []string{"agents.removeSelectedRepoFromOrgVariable"}},
	{Method: "PUT", Path: "/orgs/{org}/agents/variables/{name}/repositories/{repository_id}", Endpoints: []string{"agents.addSelectedRepoToOrgVariable"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/agents/organization-secrets", Endpoints: []string{"agents.listRepoOrganizationSecrets"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/agents/organization-variables", Endpoints: []string{"agents.listRepoOrganizationVariables"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/agents/secrets", Endpoints: []string{"agents.listRepoSecrets"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/agents/secrets/public-key", Endpoints: []string{"agents.getRepoPublicKey"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/agents/secrets/{secret_name}", Endpoints: []string{"agents.deleteRepoSecret"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/agents/secrets/{secret_name}", Endpoints: []string{"agents.getRepoSecret"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/agents/secrets/{secret_name}", Endpoints: []string{"agents.createOrUpdateRepoSecret"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/agents/variables", Endpoints: []string{"agents.listRepoVariables"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/agents/variables", Endpoints: []string{"agents.createRepoVariable"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/agents/variables/{name}", Endpoints: []string{"agents.deleteRepoVariable"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/agents/variables/{name}", Endpoints: []string{"agents.getRepoVariable"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/agents/variables/{name}", Endpoints: []string{"agents.updateRepoVariable"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/agents/secrets":                      listOrgSecrets,
	"GET /orgs/{org}/agents/secrets/public-key":           getOrgPublicKey,
	"GET /orgs/{org}/agents/variables":                    listOrgVariables,
	"GET /orgs/{org}/agents/variables/{name}":             getOrgVariable,
	"GET /repos/{owner}/{repo}/agents/secrets":            listRepoSecrets,
	"GET /repos/{owner}/{repo}/agents/secrets/public-key": getRepoPublicKey,
	"GET /repos/{owner}/{repo}/agents/variables":          listRepoVariables,
	"GET /repos/{owner}/{repo}/agents/variables/{name}":   getRepoVariable,
}

// Register adds the agents API group routes to the router.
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
