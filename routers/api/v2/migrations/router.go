// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package migrations contains the boilerplate v2 endpoints for the migrations API group.
package migrations

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the migrations API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/migrations", Endpoints: []string{"migrations.listForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/migrations", Endpoints: []string{"migrations.startForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/migrations/{migration_id}", Endpoints: []string{"migrations.getStatusForOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/migrations/{migration_id}/archive", Endpoints: []string{"migrations.deleteArchiveForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/migrations/{migration_id}/archive", Endpoints: []string{"migrations.downloadArchiveForOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/migrations/{migration_id}/repos/{repo_name}/lock", Endpoints: []string{"migrations.unlockRepoForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/migrations/{migration_id}/repositories", Endpoints: []string{"migrations.listReposForOrg"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/import", Endpoints: []string{"migrations.cancelImport"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/import", Endpoints: []string{"migrations.getImportStatus"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/import", Endpoints: []string{"migrations.updateImport"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/import", Endpoints: []string{"migrations.startImport"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/import/authors", Endpoints: []string{"migrations.getCommitAuthors"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/import/authors/{author_id}", Endpoints: []string{"migrations.mapCommitAuthor"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/import/large_files", Endpoints: []string{"migrations.getLargeFiles"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/import/lfs", Endpoints: []string{"migrations.setLfsPreference"}},
	{Method: "GET", Path: "/user/migrations", Endpoints: []string{"migrations.listForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/migrations", Endpoints: []string{"migrations.startForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/migrations/{migration_id}", Endpoints: []string{"migrations.getStatusForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/migrations/{migration_id}/archive", Endpoints: []string{"migrations.deleteArchiveForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/migrations/{migration_id}/archive", Endpoints: []string{"migrations.getArchiveForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/migrations/{migration_id}/repos/{repo_name}/lock", Endpoints: []string{"migrations.unlockRepoForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/migrations/{migration_id}/repositories", Endpoints: []string{"migrations.listReposForAuthenticatedUser", "migrations.listReposForUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/migrations":                             listOrgMigrations,
	"GET /orgs/{org}/migrations/{migration_id}":              getOrgMigration,
	"GET /orgs/{org}/migrations/{migration_id}/repositories": listOrgMigrationRepositories,
	"GET /repos/{owner}/{repo}/import":                       getImportStatus,
	"GET /repos/{owner}/{repo}/import/authors":               getCommitAuthors,
	"GET /repos/{owner}/{repo}/import/large_files":           getLargeFiles,
	"GET /user/migrations":                                   listUserMigrations,
	"GET /user/migrations/{migration_id}":                    getUserMigration,
}

// Register adds the migrations API group routes to the router.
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
