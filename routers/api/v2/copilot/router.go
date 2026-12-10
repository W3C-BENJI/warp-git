// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package copilot contains the boilerplate v2 endpoints for the copilot API group.
package copilot

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the copilot API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/copilot/billing", Endpoints: []string{"copilot.getCopilotOrganizationDetails"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/billing/seats", Endpoints: []string{"copilot.listCopilotSeats"}},
	{Method: "DELETE", Path: "/orgs/{org}/copilot/billing/selected_teams", Endpoints: []string{"copilot.cancelCopilotSeatAssignmentForTeams"}},
	{Method: "POST", Path: "/orgs/{org}/copilot/billing/selected_teams", Endpoints: []string{"copilot.addCopilotSeatsForTeams"}},
	{Method: "DELETE", Path: "/orgs/{org}/copilot/billing/selected_users", Endpoints: []string{"copilot.cancelCopilotSeatAssignmentForUsers"}},
	{Method: "POST", Path: "/orgs/{org}/copilot/billing/selected_users", Endpoints: []string{"copilot.addCopilotSeatsForUsers"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/code-review/runner", Endpoints: []string{"copilot.getOrganizationCodeReviewRunner"}},
	{Method: "PUT", Path: "/orgs/{org}/copilot/code-review/runner", Endpoints: []string{"copilot.setOrganizationCodeReviewRunner"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/code-review/settings", Endpoints: []string{"copilot.getOrganizationCodeReviewSettings"}},
	{Method: "PATCH", Path: "/orgs/{org}/copilot/code-review/settings", Endpoints: []string{"copilot.updateOrganizationCodeReviewSettings"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/coding-agent/permissions", Endpoints: []string{"copilot.getCopilotCodingAgentPermissionsOrganization"}},
	{Method: "PUT", Path: "/orgs/{org}/copilot/coding-agent/permissions", Endpoints: []string{"copilot.setCopilotCodingAgentPermissionsOrganization"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/coding-agent/permissions/repositories", Endpoints: []string{"copilot.listCopilotCodingAgentSelectedRepositoriesForOrganization"}},
	{Method: "PUT", Path: "/orgs/{org}/copilot/coding-agent/permissions/repositories", Endpoints: []string{"copilot.setCopilotCodingAgentSelectedRepositoriesForOrganization"}},
	{Method: "DELETE", Path: "/orgs/{org}/copilot/coding-agent/permissions/repositories/{repository_id}", Endpoints: []string{"copilot.disableCopilotCodingAgentForRepositoryInOrganization"}},
	{Method: "PUT", Path: "/orgs/{org}/copilot/coding-agent/permissions/repositories/{repository_id}", Endpoints: []string{"copilot.enableCopilotCodingAgentForRepositoryInOrganization"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/content_exclusion", Endpoints: []string{"copilot.copilotContentExclusionForOrganization"}},
	{Method: "PUT", Path: "/orgs/{org}/copilot/content_exclusion", Endpoints: []string{"copilot.setCopilotContentExclusionForOrganization"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/metrics", Endpoints: []string{"copilot.copilotMetricsForOrganization"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/metrics/reports/organization-1-day", Endpoints: []string{"copilot.copilotOrganizationOneDayUsageMetrics"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/metrics/reports/organization-28-day/latest", Endpoints: []string{"copilot.copilotOrganizationUsageMetrics"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/metrics/reports/repos-1-day", Endpoints: []string{"copilot.copilotOrganizationReposOneDayReport"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/metrics/reports/user-teams-1-day", Endpoints: []string{"copilot.copilotOrganizationUserTeamsOneDayReport"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/metrics/reports/users-1-day", Endpoints: []string{"copilot.copilotOrganizationUsersOneDayUsageMetrics"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/metrics/reports/users-28-day/latest", Endpoints: []string{"copilot.copilotOrganizationUsersUsageMetrics"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/policies/code-review", Endpoints: []string{"copilot.getOrganizationCodeReviewPolicy"}},
	{Method: "PUT", Path: "/orgs/{org}/copilot/policies/code-review", Endpoints: []string{"copilot.setOrganizationCodeReviewPolicy"}},
	{Method: "GET", Path: "/orgs/{org}/copilot/usage", Endpoints: []string{"copilot.usageMetricsForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/members/{username}/copilot", Endpoints: []string{"copilot.getCopilotSeatDetailsForUser"}},
	{Method: "GET", Path: "/orgs/{org}/team/{team_slug}/copilot/metrics", Endpoints: []string{"copilot.copilotMetricsForTeam"}},
	{Method: "GET", Path: "/orgs/{org}/team/{team_slug}/copilot/usage", Endpoints: []string{"copilot.usageMetricsForTeam"}},
	{Method: "DELETE", Path: "/orgs/{org}/teams/{team_slug}/copilot/customizations", Endpoints: []string{"copilot.deleteCopilotTeamCustomizations"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/copilot/customizations", Endpoints: []string{"copilot.getCopilotTeamCustomizations"}},
	{Method: "PUT", Path: "/orgs/{org}/teams/{team_slug}/copilot/customizations", Endpoints: []string{"copilot.setCopilotTeamCustomizations"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/copilot/cloud-agent/configuration", Endpoints: []string{"copilot.getCopilotCloudAgentConfiguration"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/copilot/code-review/settings", Endpoints: []string{"copilot.getRepositoryCodeReviewSettings"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/copilot/code-review/settings", Endpoints: []string{"copilot.updateRepositoryCodeReviewSettings"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/copilot/billing":                             getOrganizationDetails,
	"GET /orgs/{org}/copilot/billing/seats":                       listSeats,
	"GET /orgs/{org}/copilot/metrics":                             organizationMetrics,
	"GET /orgs/{org}/copilot/usage":                               organizationUsage,
	"GET /orgs/{org}/members/{username}/copilot":                  getSeatDetailsForUser,
	"GET /orgs/{org}/team/{team_slug}/copilot/metrics":            teamMetrics,
	"GET /repos/{owner}/{repo}/copilot/cloud-agent/configuration": getCloudAgentConfiguration,
	"GET /repos/{owner}/{repo}/copilot/code-review/settings":      getRepositoryCodeReviewSettings,
}

// Register adds the copilot API group routes to the router.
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
