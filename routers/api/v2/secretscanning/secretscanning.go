// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package secretscanning contains the boilerplate v2 endpoints for the secretscanning API group.
package secretscanning

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the secretscanning API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/enterprises/{enterprise}/secret-scanning/alerts", Endpoints: []string{"secretscanning.listAlertsForEnterprise"}},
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

// Register adds the secretscanning API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
