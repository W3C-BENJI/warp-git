// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package securityadvisories contains the boilerplate v2 endpoints for the securityadvisories API group.
package securityadvisories

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the securityadvisories API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/advisories", Endpoints: []string{"securityadvisories.listGlobalAdvisories"}},
	{Method: "GET", Path: "/advisories/{ghsa_id}", Endpoints: []string{"securityadvisories.getGlobalAdvisory"}},
	{Method: "GET", Path: "/orgs/{org}/security-advisories", Endpoints: []string{"securityadvisories.listOrgRepositoryAdvisories"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/security-advisories", Endpoints: []string{"securityadvisories.listRepositoryAdvisories"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/security-advisories", Endpoints: []string{"securityadvisories.createRepositoryAdvisory"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/security-advisories/reports", Endpoints: []string{"securityadvisories.createPrivateVulnerabilityReport"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/security-advisories/{ghsa_id}", Endpoints: []string{"securityadvisories.getRepositoryAdvisory"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/security-advisories/{ghsa_id}", Endpoints: []string{"securityadvisories.updateRepositoryAdvisory"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments", Endpoints: []string{"securityadvisories.listRepositoryAdvisoryComments"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments", Endpoints: []string{"securityadvisories.createRepositoryAdvisoryComment"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments/{comment_id}", Endpoints: []string{"securityadvisories.getRepositoryAdvisoryComment"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments/{comment_id}", Endpoints: []string{"securityadvisories.updateRepositoryAdvisoryComment"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/security-advisories/{ghsa_id}/cve", Endpoints: []string{"securityadvisories.createRepositoryAdvisoryCveRequest"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/security-advisories/{ghsa_id}/forks", Endpoints: []string{"securityadvisories.createFork"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /advisories":                                                               listGlobalAdvisories,
	"GET /advisories/{ghsa_id}":                                                     getGlobalAdvisory,
	"GET /orgs/{org}/security-advisories":                                           listOrgRepositoryAdvisories,
	"GET /repos/{owner}/{repo}/security-advisories":                                 listRepositoryAdvisories,
	"GET /repos/{owner}/{repo}/security-advisories/{ghsa_id}":                       getRepositoryAdvisory,
	"GET /repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments":              listRepositoryAdvisoryComments,
	"GET /repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments/{comment_id}": getRepositoryAdvisoryComment,
}

// Register adds the securityadvisories API group routes to the router.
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
