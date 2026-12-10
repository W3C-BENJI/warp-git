// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package packages contains the v2 endpoints for the packages API group.
package packages

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the packages API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/docker/conflicts", Endpoints: []string{"packages.listDockerMigrationConflictingPackagesForOrganization"}},
	{Method: "GET", Path: "/orgs/{org}/packages", Endpoints: []string{"packages.listPackagesForOrganization"}},
	{Method: "DELETE", Path: "/orgs/{org}/packages/{package_type}/{package_name}", Endpoints: []string{"packages.deletePackageForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/packages/{package_type}/{package_name}", Endpoints: []string{"packages.getPackageForOrganization"}},
	{Method: "POST", Path: "/orgs/{org}/packages/{package_type}/{package_name}/restore", Endpoints: []string{"packages.restorePackageForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/packages/{package_type}/{package_name}/versions", Endpoints: []string{"packages.getAllPackageVersionsForAPackageOwnedByAnOrg", "packages.getAllPackageVersionsForPackageOwnedByOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/packages/{package_type}/{package_name}/versions/{package_version_id}", Endpoints: []string{"packages.deletePackageVersionForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/packages/{package_type}/{package_name}/versions/{package_version_id}", Endpoints: []string{"packages.getPackageVersionForOrganization"}},
	{Method: "POST", Path: "/orgs/{org}/packages/{package_type}/{package_name}/versions/{package_version_id}/restore", Endpoints: []string{"packages.restorePackageVersionForOrg"}},
	{Method: "GET", Path: "/user/docker/conflicts", Endpoints: []string{"packages.listDockerMigrationConflictingPackagesForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/packages", Endpoints: []string{"packages.listPackagesForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/packages/{package_type}/{package_name}", Endpoints: []string{"packages.deletePackageForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/packages/{package_type}/{package_name}", Endpoints: []string{"packages.getPackageForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/packages/{package_type}/{package_name}/restore", Endpoints: []string{"packages.restorePackageForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/packages/{package_type}/{package_name}/versions", Endpoints: []string{"packages.getAllPackageVersionsForAPackageOwnedByTheAuthenticatedUser", "packages.getAllPackageVersionsForPackageOwnedByAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/packages/{package_type}/{package_name}/versions/{package_version_id}", Endpoints: []string{"packages.deletePackageVersionForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/packages/{package_type}/{package_name}/versions/{package_version_id}", Endpoints: []string{"packages.getPackageVersionForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/packages/{package_type}/{package_name}/versions/{package_version_id}/restore", Endpoints: []string{"packages.restorePackageVersionForAuthenticatedUser"}},
	{Method: "GET", Path: "/users/{username}/docker/conflicts", Endpoints: []string{"packages.listDockerMigrationConflictingPackagesForUser"}},
	{Method: "GET", Path: "/users/{username}/packages", Endpoints: []string{"packages.listPackagesForUser"}},
	{Method: "DELETE", Path: "/users/{username}/packages/{package_type}/{package_name}", Endpoints: []string{"packages.deletePackageForUser"}},
	{Method: "GET", Path: "/users/{username}/packages/{package_type}/{package_name}", Endpoints: []string{"packages.getPackageForUser"}},
	{Method: "POST", Path: "/users/{username}/packages/{package_type}/{package_name}/restore", Endpoints: []string{"packages.restorePackageForUser"}},
	{Method: "GET", Path: "/users/{username}/packages/{package_type}/{package_name}/versions", Endpoints: []string{"packages.getAllPackageVersionsForPackageOwnedByUser"}},
	{Method: "DELETE", Path: "/users/{username}/packages/{package_type}/{package_name}/versions/{package_version_id}", Endpoints: []string{"packages.deletePackageVersionForUser"}},
	{Method: "GET", Path: "/users/{username}/packages/{package_type}/{package_name}/versions/{package_version_id}", Endpoints: []string{"packages.getPackageVersionForUser"}},
	{Method: "POST", Path: "/users/{username}/packages/{package_type}/{package_name}/versions/{package_version_id}/restore", Endpoints: []string{"packages.restorePackageVersionForUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep the
// shared echo response until their handler is written.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/packages":                                                             listOrgPackages,
	"GET /orgs/{org}/packages/{package_type}/{package_name}":                               getOrgPackage,
	"GET /orgs/{org}/packages/{package_type}/{package_name}/versions":                      listOrgPackageVersions,
	"GET /orgs/{org}/packages/{package_type}/{package_name}/versions/{package_version_id}": getOrgPackageVersion,
	"GET /user/packages":                                                    listAuthenticatedUserPackages,
	"GET /users/{username}/packages":                                        listUserPackages,
	"GET /users/{username}/packages/{package_type}/{package_name}":          getUserPackage,
	"GET /users/{username}/packages/{package_type}/{package_name}/versions": listUserPackageVersions,
}

// Register adds the packages API group routes to the router.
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
