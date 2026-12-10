// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package codespaces contains the boilerplate v2 endpoints for the codespaces API group.
package codespaces

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the codespaces API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/codespaces", Endpoints: []string{"codespaces.listInOrganization"}},
	{Method: "PUT", Path: "/orgs/{org}/codespaces/access", Endpoints: []string{"codespaces.setCodespacesAccess"}},
	{Method: "DELETE", Path: "/orgs/{org}/codespaces/access/selected_users", Endpoints: []string{"codespaces.deleteCodespacesAccessUsers"}},
	{Method: "POST", Path: "/orgs/{org}/codespaces/access/selected_users", Endpoints: []string{"codespaces.setCodespacesAccessUsers"}},
	{Method: "GET", Path: "/orgs/{org}/codespaces/secrets", Endpoints: []string{"codespaces.listOrgSecrets"}},
	{Method: "GET", Path: "/orgs/{org}/codespaces/secrets/public-key", Endpoints: []string{"codespaces.getOrgPublicKey"}},
	{Method: "DELETE", Path: "/orgs/{org}/codespaces/secrets/{secret_name}", Endpoints: []string{"codespaces.deleteOrgSecret"}},
	{Method: "GET", Path: "/orgs/{org}/codespaces/secrets/{secret_name}", Endpoints: []string{"codespaces.getOrgSecret"}},
	{Method: "PUT", Path: "/orgs/{org}/codespaces/secrets/{secret_name}", Endpoints: []string{"codespaces.createOrUpdateOrgSecret"}},
	{Method: "GET", Path: "/orgs/{org}/codespaces/secrets/{secret_name}/repositories", Endpoints: []string{"codespaces.listSelectedReposForOrgSecret"}},
	{Method: "PUT", Path: "/orgs/{org}/codespaces/secrets/{secret_name}/repositories", Endpoints: []string{"codespaces.setSelectedReposForOrgSecret"}},
	{Method: "DELETE", Path: "/orgs/{org}/codespaces/secrets/{secret_name}/repositories/{repository_id}", Endpoints: []string{"codespaces.removeSelectedRepoFromOrgSecret"}},
	{Method: "PUT", Path: "/orgs/{org}/codespaces/secrets/{secret_name}/repositories/{repository_id}", Endpoints: []string{"codespaces.addSelectedRepoToOrgSecret"}},
	{Method: "GET", Path: "/orgs/{org}/members/{username}/codespaces", Endpoints: []string{"codespaces.getCodespacesForUserInOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/members/{username}/codespaces/{codespace_name}", Endpoints: []string{"codespaces.deleteFromOrganization"}},
	{Method: "POST", Path: "/orgs/{org}/members/{username}/codespaces/{codespace_name}/stop", Endpoints: []string{"codespaces.stopInOrganization"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/codespaces", Endpoints: []string{"codespaces.listInRepositoryForAuthenticatedUser"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/codespaces", Endpoints: []string{"codespaces.createWithRepoForAuthenticatedUser"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/codespaces/devcontainers", Endpoints: []string{"codespaces.listDevcontainersInRepositoryForAuthenticatedUser"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/codespaces/machines", Endpoints: []string{"codespaces.repoMachinesForAuthenticatedUser"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/codespaces/new", Endpoints: []string{"codespaces.preFlightWithRepoForAuthenticatedUser"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/codespaces/permissions_check", Endpoints: []string{"codespaces.checkPermissionsForDevcontainer"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/codespaces/secrets", Endpoints: []string{"codespaces.listRepoSecrets"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/codespaces/secrets/public-key", Endpoints: []string{"codespaces.getRepoPublicKey"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/codespaces/secrets/{secret_name}", Endpoints: []string{"codespaces.deleteRepoSecret"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/codespaces/secrets/{secret_name}", Endpoints: []string{"codespaces.getRepoSecret"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/codespaces/secrets/{secret_name}", Endpoints: []string{"codespaces.createOrUpdateRepoSecret"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/codespaces", Endpoints: []string{"codespaces.createWithPrForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/codespaces", Endpoints: []string{"codespaces.listForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/codespaces", Endpoints: []string{"codespaces.createForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/codespaces/secrets", Endpoints: []string{"codespaces.listSecretsForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/codespaces/secrets/public-key", Endpoints: []string{"codespaces.getPublicKeyForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/codespaces/secrets/{secret_name}", Endpoints: []string{"codespaces.deleteSecretForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/codespaces/secrets/{secret_name}", Endpoints: []string{"codespaces.getSecretForAuthenticatedUser"}},
	{Method: "PUT", Path: "/user/codespaces/secrets/{secret_name}", Endpoints: []string{"codespaces.createOrUpdateSecretForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/codespaces/secrets/{secret_name}/repositories", Endpoints: []string{"codespaces.listRepositoriesForSecretForAuthenticatedUser"}},
	{Method: "PUT", Path: "/user/codespaces/secrets/{secret_name}/repositories", Endpoints: []string{"codespaces.setRepositoriesForSecretForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/codespaces/secrets/{secret_name}/repositories/{repository_id}", Endpoints: []string{"codespaces.removeRepositoryForSecretForAuthenticatedUser"}},
	{Method: "PUT", Path: "/user/codespaces/secrets/{secret_name}/repositories/{repository_id}", Endpoints: []string{"codespaces.addRepositoryForSecretForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/codespaces/{codespace_name}", Endpoints: []string{"codespaces.deleteForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/codespaces/{codespace_name}", Endpoints: []string{"codespaces.getForAuthenticatedUser"}},
	{Method: "PATCH", Path: "/user/codespaces/{codespace_name}", Endpoints: []string{"codespaces.updateForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/codespaces/{codespace_name}/exports", Endpoints: []string{"codespaces.exportForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/codespaces/{codespace_name}/exports/{export_id}", Endpoints: []string{"codespaces.getExportDetailsForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/codespaces/{codespace_name}/machines", Endpoints: []string{"codespaces.codespaceMachinesForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/codespaces/{codespace_name}/publish", Endpoints: []string{"codespaces.publishForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/codespaces/{codespace_name}/start", Endpoints: []string{"codespaces.startForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/codespaces/{codespace_name}/stop", Endpoints: []string{"codespaces.stopForAuthenticatedUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/codespaces":                         listInOrganization,
	"GET /orgs/{org}/codespaces/secrets":                 listOrgSecrets,
	"GET /orgs/{org}/members/{username}/codespaces":      getCodespacesForUserInOrg,
	"GET /repos/{owner}/{repo}/codespaces":               listInRepositoryForAuthenticatedUser,
	"GET /repos/{owner}/{repo}/codespaces/devcontainers": listDevcontainersInRepositoryForAuthenticatedUser,
	"GET /repos/{owner}/{repo}/codespaces/machines":      repoMachinesForAuthenticatedUser,
	"GET /user/codespaces":                               listForAuthenticatedUser,
	"GET /user/codespaces/{codespace_name}":              getForAuthenticatedUser,
}

// Register adds the codespaces API group routes to the router.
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
