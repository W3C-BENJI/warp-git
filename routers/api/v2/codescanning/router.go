// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package codescanning contains the boilerplate v2 endpoints for the codescanning API group.
package codescanning

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the codescanning API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/code-scanning/ai-scan", Endpoints: []string{"codescanning.getAiScanEnablementForOrg"}},
	{Method: "PATCH", Path: "/orgs/{org}/code-scanning/ai-scan", Endpoints: []string{"codescanning.updateAiScanEnablementForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/code-scanning/alerts", Endpoints: []string{"codescanning.listAlertsForOrg"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/ai-scan", Endpoints: []string{"codescanning.getAiScanEnablement"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/code-scanning/ai-scan", Endpoints: []string{"codescanning.updateAiScanEnablement"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/alerts", Endpoints: []string{"codescanning.listAlertsForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/alerts/{alert_number}", Endpoints: []string{"codescanning.getAlert"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/code-scanning/alerts/{alert_number}", Endpoints: []string{"codescanning.updateAlert"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/alerts/{alert_number}/autofix", Endpoints: []string{"codescanning.getAutofix"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/code-scanning/alerts/{alert_number}/autofix", Endpoints: []string{"codescanning.createAutofix"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/code-scanning/alerts/{alert_number}/autofix/commits", Endpoints: []string{"codescanning.commitAutofix"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/alerts/{alert_number}/instances", Endpoints: []string{"codescanning.listAlertInstances", "codescanning.listAlertsInstances"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/analyses", Endpoints: []string{"codescanning.listRecentAnalyses"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/code-scanning/analyses/{analysis_id}", Endpoints: []string{"codescanning.deleteAnalysis"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/analyses/{analysis_id}", Endpoints: []string{"codescanning.getAnalysis"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/codeql/databases", Endpoints: []string{"codescanning.listCodeqlDatabases"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/code-scanning/codeql/databases/{language}", Endpoints: []string{"codescanning.deleteCodeqlDatabase"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/codeql/databases/{language}", Endpoints: []string{"codescanning.getCodeqlDatabase"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/code-scanning/codeql/variant-analyses", Endpoints: []string{"codescanning.createVariantAnalysis"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/codeql/variant-analyses/{codeql_variant_analysis_id}", Endpoints: []string{"codescanning.getVariantAnalysis"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/codeql/variant-analyses/{codeql_variant_analysis_id}/repos/{repo_owner}/{repo_name}", Endpoints: []string{"codescanning.getVariantAnalysisRepoTask"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/default-setup", Endpoints: []string{"codescanning.getDefaultSetup"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/code-scanning/default-setup", Endpoints: []string{"codescanning.updateDefaultSetup"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/code-scanning/sarifs", Endpoints: []string{"codescanning.uploadSarif"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/code-scanning/sarifs/{sarif_id}", Endpoints: []string{"codescanning.getSarif"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/code-scanning/alerts":                                    listAlertsForOrg,
	"GET /repos/{owner}/{repo}/code-scanning/alerts":                          listAlertsForRepo,
	"GET /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}":           getAlert,
	"GET /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}/instances": listAlertInstances,
	"GET /repos/{owner}/{repo}/code-scanning/analyses":                        listRecentAnalyses,
	"GET /repos/{owner}/{repo}/code-scanning/analyses/{analysis_id}":          getAnalysis,
	"GET /repos/{owner}/{repo}/code-scanning/codeql/databases":                listCodeQLDatabases,
	"GET /repos/{owner}/{repo}/code-scanning/codeql/databases/{language}":     getCodeQLDatabase,
}

// Register adds the codescanning API group routes to the router.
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
