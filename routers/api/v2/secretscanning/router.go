// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package secretscanning contains the v2 endpoints for the secretscanning API group.
package secretscanning

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the secretscanning API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/secret-scanning/alerts", Endpoints: []string{"secretscanning.listAlertsForOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/secret-scanning/custom-patterns", Endpoints: []string{"secretscanning.bulkDeleteOrgCustomPatterns"}},
	{Method: "GET", Path: "/orgs/{org}/secret-scanning/custom-patterns", Endpoints: []string{"secretscanning.listOrgCustomPatterns"}},
	{Method: "POST", Path: "/orgs/{org}/secret-scanning/custom-patterns", Endpoints: []string{"secretscanning.bulkCreateOrgCustomPatterns"}},
	{Method: "POST", Path: "/orgs/{org}/secret-scanning/custom-patterns/dry-runs", Endpoints: []string{"secretscanning.bulkDryRunOrgCustomPatterns"}},
	{Method: "DELETE", Path: "/orgs/{org}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}", Endpoints: []string{"secretscanning.cancelBulkDryRunOrgCustomPatterns"}},
	{Method: "GET", Path: "/orgs/{org}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}", Endpoints: []string{"secretscanning.getBulkDryRunOrgCustomPatterns"}},
	{Method: "PATCH", Path: "/orgs/{org}/secret-scanning/custom-patterns/{pattern_id}", Endpoints: []string{"secretscanning.updateOrgCustomPattern"}},
	{Method: "GET", Path: "/orgs/{org}/secret-scanning/pattern-configurations", Endpoints: []string{"secretscanning.listOrgPatternConfigs"}},
	{Method: "PATCH", Path: "/orgs/{org}/secret-scanning/pattern-configurations", Endpoints: []string{"secretscanning.updateOrgPatternConfigs"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/secret-scanning/alerts", Endpoints: []string{"secretscanning.listAlertsForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/secret-scanning/alerts/{alert_number}", Endpoints: []string{"secretscanning.getAlert"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/secret-scanning/alerts/{alert_number}", Endpoints: []string{"secretscanning.updateAlert"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/secret-scanning/alerts/{alert_number}/locations", Endpoints: []string{"secretscanning.listLocationsForAlert"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/secret-scanning/custom-patterns", Endpoints: []string{"secretscanning.bulkDeleteRepoCustomPatterns"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/secret-scanning/custom-patterns", Endpoints: []string{"secretscanning.listRepoCustomPatterns"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/secret-scanning/custom-patterns", Endpoints: []string{"secretscanning.bulkCreateRepoCustomPatterns"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/secret-scanning/custom-patterns/dry-runs", Endpoints: []string{"secretscanning.bulkDryRunRepoCustomPatterns"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}", Endpoints: []string{"secretscanning.cancelBulkDryRunRepoCustomPatterns"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}", Endpoints: []string{"secretscanning.getBulkDryRunRepoCustomPatterns"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/secret-scanning/custom-patterns/{pattern_id}", Endpoints: []string{"secretscanning.updateRepoCustomPattern"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/secret-scanning/push-protection-bypasses", Endpoints: []string{"secretscanning.createPushProtectionBypass"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/secret-scanning/scan-history", Endpoints: []string{"secretscanning.getScanHistory"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/secret-scanning/alerts":                                          listOrgAlerts,
	"GET /orgs/{org}/secret-scanning/custom-patterns":                                 listOrgCustomPatterns,
	"GET /orgs/{org}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}":           getOrgDryRun,
	"GET /repos/{owner}/{repo}/secret-scanning/alerts":                                listRepoAlerts,
	"GET /repos/{owner}/{repo}/secret-scanning/alerts/{alert_number}":                 getAlert,
	"GET /repos/{owner}/{repo}/secret-scanning/alerts/{alert_number}/locations":       listAlertLocations,
	"GET /repos/{owner}/{repo}/secret-scanning/custom-patterns":                       listRepoCustomPatterns,
	"GET /repos/{owner}/{repo}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}": getRepoDryRun,
}

// Register adds the secretscanning API group routes to the router.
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
