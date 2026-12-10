// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package orgs contains the boilerplate v2 endpoints for the orgs API group.
package orgs

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the orgs API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/organizations", Endpoints: []string{"orgs.list"}},
	{Method: "DELETE", Path: "/orgs/{org}", Endpoints: []string{"orgs.delete"}},
	{Method: "GET", Path: "/orgs/{org}", Endpoints: []string{"orgs.get"}},
	{Method: "PATCH", Path: "/orgs/{org}", Endpoints: []string{"orgs.update"}},
	{Method: "POST", Path: "/orgs/{org}/artifacts/metadata/deployment-record", Endpoints: []string{"orgs.createArtifactDeploymentRecord"}},
	{Method: "POST", Path: "/orgs/{org}/artifacts/metadata/deployment-record/cluster/{cluster}", Endpoints: []string{"orgs.setClusterDeploymentRecords"}},
	{Method: "POST", Path: "/orgs/{org}/artifacts/metadata/deployment-record/cluster/{cluster}/jobs", Endpoints: []string{"orgs.createClusterDeploymentRecordsJob"}},
	{Method: "GET", Path: "/orgs/{org}/artifacts/metadata/deployment-record/cluster/{cluster}/jobs/{job_id}", Endpoints: []string{"orgs.getClusterDeploymentRecordsJob"}},
	{Method: "POST", Path: "/orgs/{org}/artifacts/metadata/storage-record", Endpoints: []string{"orgs.createArtifactStorageRecord"}},
	{Method: "GET", Path: "/orgs/{org}/artifacts/{subject_digest}/metadata/deployment-records", Endpoints: []string{"orgs.listArtifactDeploymentRecords"}},
	{Method: "GET", Path: "/orgs/{org}/artifacts/{subject_digest}/metadata/storage-records", Endpoints: []string{"orgs.listArtifactStorageRecords"}},
	{Method: "POST", Path: "/orgs/{org}/attestations/bulk-list", Endpoints: []string{"orgs.listAttestationsBulk"}},
	{Method: "POST", Path: "/orgs/{org}/attestations/delete-request", Endpoints: []string{"orgs.deleteAttestationsBulk"}},
	{Method: "DELETE", Path: "/orgs/{org}/attestations/digest/{subject_digest}", Endpoints: []string{"orgs.deleteAttestationsBySubjectDigest"}},
	{Method: "GET", Path: "/orgs/{org}/attestations/repositories", Endpoints: []string{"orgs.listAttestationRepositories"}},
	{Method: "DELETE", Path: "/orgs/{org}/attestations/{attestation_id}", Endpoints: []string{"orgs.deleteAttestationsById"}},
	{Method: "GET", Path: "/orgs/{org}/attestations/{subject_digest}", Endpoints: []string{"orgs.listAttestations"}},
	{Method: "GET", Path: "/orgs/{org}/blocks", Endpoints: []string{"orgs.listBlockedUsers"}},
	{Method: "DELETE", Path: "/orgs/{org}/blocks/{username}", Endpoints: []string{"orgs.unblockUser"}},
	{Method: "GET", Path: "/orgs/{org}/blocks/{username}", Endpoints: []string{"orgs.checkBlockedUser"}},
	{Method: "PUT", Path: "/orgs/{org}/blocks/{username}", Endpoints: []string{"orgs.blockUser"}},
	{Method: "GET", Path: "/orgs/{org}/failed_invitations", Endpoints: []string{"orgs.listFailedInvitations"}},
	{Method: "GET", Path: "/orgs/{org}/hooks", Endpoints: []string{"orgs.listWebhooks"}},
	{Method: "POST", Path: "/orgs/{org}/hooks", Endpoints: []string{"orgs.createWebhook"}},
	{Method: "DELETE", Path: "/orgs/{org}/hooks/{hook_id}", Endpoints: []string{"orgs.deleteWebhook"}},
	{Method: "GET", Path: "/orgs/{org}/hooks/{hook_id}", Endpoints: []string{"orgs.getWebhook"}},
	{Method: "PATCH", Path: "/orgs/{org}/hooks/{hook_id}", Endpoints: []string{"orgs.updateWebhook"}},
	{Method: "GET", Path: "/orgs/{org}/hooks/{hook_id}/config", Endpoints: []string{"orgs.getWebhookConfigForOrg"}},
	{Method: "PATCH", Path: "/orgs/{org}/hooks/{hook_id}/config", Endpoints: []string{"orgs.updateWebhookConfigForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/hooks/{hook_id}/deliveries", Endpoints: []string{"orgs.listWebhookDeliveries"}},
	{Method: "GET", Path: "/orgs/{org}/hooks/{hook_id}/deliveries/{delivery_id}", Endpoints: []string{"orgs.getWebhookDelivery"}},
	{Method: "POST", Path: "/orgs/{org}/hooks/{hook_id}/deliveries/{delivery_id}/attempts", Endpoints: []string{"orgs.redeliverWebhookDelivery"}},
	{Method: "POST", Path: "/orgs/{org}/hooks/{hook_id}/pings", Endpoints: []string{"orgs.pingWebhook"}},
	{Method: "GET", Path: "/orgs/{org}/insights/api/route-stats/{actor_type}/{actor_id}", Endpoints: []string{"orgs.getRouteStatsByActor"}},
	{Method: "GET", Path: "/orgs/{org}/insights/api/subject-stats", Endpoints: []string{"orgs.getSubjectStats"}},
	{Method: "GET", Path: "/orgs/{org}/insights/api/summary-stats", Endpoints: []string{"orgs.getSummaryStats"}},
	{Method: "GET", Path: "/orgs/{org}/insights/api/summary-stats/users/{user_id}", Endpoints: []string{"orgs.getSummaryStatsByUser"}},
	{Method: "GET", Path: "/orgs/{org}/insights/api/summary-stats/{actor_type}/{actor_id}", Endpoints: []string{"orgs.getSummaryStatsByActor"}},
	{Method: "GET", Path: "/orgs/{org}/insights/api/time-stats", Endpoints: []string{"orgs.getTimeStats"}},
	{Method: "GET", Path: "/orgs/{org}/insights/api/time-stats/users/{user_id}", Endpoints: []string{"orgs.getTimeStatsByUser"}},
	{Method: "GET", Path: "/orgs/{org}/insights/api/time-stats/{actor_type}/{actor_id}", Endpoints: []string{"orgs.getTimeStatsByActor"}},
	{Method: "GET", Path: "/orgs/{org}/insights/api/user-stats/{user_id}", Endpoints: []string{"orgs.getUserStats"}},
	{Method: "GET", Path: "/orgs/{org}/installations", Endpoints: []string{"orgs.listAppInstallations"}},
	{Method: "GET", Path: "/orgs/{org}/invitations", Endpoints: []string{"orgs.listPendingInvitations"}},
	{Method: "POST", Path: "/orgs/{org}/invitations", Endpoints: []string{"orgs.createInvitation"}},
	{Method: "DELETE", Path: "/orgs/{org}/invitations/{invitation_id}", Endpoints: []string{"orgs.cancelInvitation"}},
	{Method: "GET", Path: "/orgs/{org}/invitations/{invitation_id}/teams", Endpoints: []string{"orgs.listInvitationTeams"}},
	{Method: "GET", Path: "/orgs/{org}/issue-fields", Endpoints: []string{"orgs.listIssueFields"}},
	{Method: "POST", Path: "/orgs/{org}/issue-fields", Endpoints: []string{"orgs.createIssueField"}},
	{Method: "DELETE", Path: "/orgs/{org}/issue-fields/{issue_field_id}", Endpoints: []string{"orgs.deleteIssueField"}},
	{Method: "PATCH", Path: "/orgs/{org}/issue-fields/{issue_field_id}", Endpoints: []string{"orgs.updateIssueField"}},
	{Method: "GET", Path: "/orgs/{org}/issue-types", Endpoints: []string{"orgs.listIssueTypes"}},
	{Method: "POST", Path: "/orgs/{org}/issue-types", Endpoints: []string{"orgs.createIssueType"}},
	{Method: "DELETE", Path: "/orgs/{org}/issue-types/{issue_type_id}", Endpoints: []string{"orgs.deleteIssueType"}},
	{Method: "PUT", Path: "/orgs/{org}/issue-types/{issue_type_id}", Endpoints: []string{"orgs.updateIssueType"}},
	{Method: "GET", Path: "/orgs/{org}/members", Endpoints: []string{"orgs.listMembers"}},
	{Method: "DELETE", Path: "/orgs/{org}/members/{username}", Endpoints: []string{"orgs.removeMember"}},
	{Method: "GET", Path: "/orgs/{org}/members/{username}", Endpoints: []string{"orgs.checkMembershipForUser"}},
	{Method: "DELETE", Path: "/orgs/{org}/memberships/{username}", Endpoints: []string{"orgs.removeMembershipForUser"}},
	{Method: "GET", Path: "/orgs/{org}/memberships/{username}", Endpoints: []string{"orgs.getMembershipForUser"}},
	{Method: "PUT", Path: "/orgs/{org}/memberships/{username}", Endpoints: []string{"orgs.setMembershipForUser"}},
	{Method: "GET", Path: "/orgs/{org}/organization-fine-grained-permissions", Endpoints: []string{"orgs.listOrganizationFineGrainedPermissions"}},
	{Method: "GET", Path: "/orgs/{org}/organization-roles", Endpoints: []string{"orgs.listOrgRoles"}},
	{Method: "DELETE", Path: "/orgs/{org}/organization-roles/teams/{team_slug}", Endpoints: []string{"orgs.revokeAllOrgRolesTeam"}},
	{Method: "DELETE", Path: "/orgs/{org}/organization-roles/teams/{team_slug}/{role_id}", Endpoints: []string{"orgs.revokeOrgRoleTeam"}},
	{Method: "PUT", Path: "/orgs/{org}/organization-roles/teams/{team_slug}/{role_id}", Endpoints: []string{"orgs.assignTeamToOrgRole"}},
	{Method: "DELETE", Path: "/orgs/{org}/organization-roles/users/{username}", Endpoints: []string{"orgs.revokeAllOrgRolesUser"}},
	{Method: "DELETE", Path: "/orgs/{org}/organization-roles/users/{username}/{role_id}", Endpoints: []string{"orgs.revokeOrgRoleUser"}},
	{Method: "PUT", Path: "/orgs/{org}/organization-roles/users/{username}/{role_id}", Endpoints: []string{"orgs.assignUserToOrgRole"}},
	{Method: "GET", Path: "/orgs/{org}/organization-roles/{role_id}", Endpoints: []string{"orgs.getOrgRole"}},
	{Method: "GET", Path: "/orgs/{org}/organization-roles/{role_id}/teams", Endpoints: []string{"orgs.listOrgRoleTeams"}},
	{Method: "GET", Path: "/orgs/{org}/organization-roles/{role_id}/users", Endpoints: []string{"orgs.listOrgRoleUsers"}},
	{Method: "GET", Path: "/orgs/{org}/outside_collaborators", Endpoints: []string{"orgs.listOutsideCollaborators"}},
	{Method: "DELETE", Path: "/orgs/{org}/outside_collaborators/{username}", Endpoints: []string{"orgs.removeOutsideCollaborator"}},
	{Method: "PUT", Path: "/orgs/{org}/outside_collaborators/{username}", Endpoints: []string{"orgs.convertMemberToOutsideCollaborator"}},
	{Method: "GET", Path: "/orgs/{org}/personal-access-token-requests", Endpoints: []string{"orgs.listPatGrantRequests"}},
	{Method: "POST", Path: "/orgs/{org}/personal-access-token-requests", Endpoints: []string{"orgs.reviewPatGrantRequestsInBulk"}},
	{Method: "POST", Path: "/orgs/{org}/personal-access-token-requests/{pat_request_id}", Endpoints: []string{"orgs.reviewPatGrantRequest"}},
	{Method: "GET", Path: "/orgs/{org}/personal-access-token-requests/{pat_request_id}/repositories", Endpoints: []string{"orgs.listPatGrantRequestRepositories"}},
	{Method: "GET", Path: "/orgs/{org}/personal-access-tokens", Endpoints: []string{"orgs.listPatGrants"}},
	{Method: "POST", Path: "/orgs/{org}/personal-access-tokens", Endpoints: []string{"orgs.updatePatAccesses"}},
	{Method: "POST", Path: "/orgs/{org}/personal-access-tokens/{pat_id}", Endpoints: []string{"orgs.updatePatAccess"}},
	{Method: "GET", Path: "/orgs/{org}/personal-access-tokens/{pat_id}/repositories", Endpoints: []string{"orgs.listPatGrantRepositories"}},
	{Method: "GET", Path: "/orgs/{org}/properties/installations", Endpoints: []string{"orgs.externalPropertiesForReposGetOrganizationAppInstallations"}},
	{Method: "POST", Path: "/orgs/{org}/properties/installations", Endpoints: []string{"orgs.externalPropertiesForReposRegisterOrganizationAppInstallation"}},
	{Method: "GET", Path: "/orgs/{org}/properties/installations/schema", Endpoints: []string{"orgs.externalPropertiesForReposGetOrganizationDefinitions"}},
	{Method: "PATCH", Path: "/orgs/{org}/properties/installations/values", Endpoints: []string{"orgs.externalPropertiesForReposCreateOrUpdateOrganizationValues"}},
	{Method: "DELETE", Path: "/orgs/{org}/properties/installations/values/{property_name}", Endpoints: []string{"orgs.externalPropertiesForReposDeleteOrganizationValues"}},
	{Method: "PATCH", Path: "/orgs/{org}/properties/installations/values/{property_name}", Endpoints: []string{"orgs.externalPropertiesForReposCreateOrUpdateValuesForOrganizationProperty"}},
	{Method: "GET", Path: "/orgs/{org}/properties/schema", Endpoints: []string{"orgs.getAllCustomProperties"}},
	{Method: "PATCH", Path: "/orgs/{org}/properties/schema", Endpoints: []string{"orgs.createOrUpdateCustomProperties"}},
	{Method: "DELETE", Path: "/orgs/{org}/properties/schema/{custom_property_name}", Endpoints: []string{"orgs.removeCustomProperty"}},
	{Method: "GET", Path: "/orgs/{org}/properties/schema/{custom_property_name}", Endpoints: []string{"orgs.getCustomProperty"}},
	{Method: "PUT", Path: "/orgs/{org}/properties/schema/{custom_property_name}", Endpoints: []string{"orgs.createOrUpdateCustomProperty"}},
	{Method: "GET", Path: "/orgs/{org}/properties/values", Endpoints: []string{"orgs.listCustomPropertiesValuesForRepos"}},
	{Method: "PATCH", Path: "/orgs/{org}/properties/values", Endpoints: []string{"orgs.createOrUpdateCustomPropertiesValuesForRepos"}},
	{Method: "GET", Path: "/orgs/{org}/public_members", Endpoints: []string{"orgs.listPublicMembers"}},
	{Method: "DELETE", Path: "/orgs/{org}/public_members/{username}", Endpoints: []string{"orgs.removePublicMembershipForAuthenticatedUser"}},
	{Method: "GET", Path: "/orgs/{org}/public_members/{username}", Endpoints: []string{"orgs.checkPublicMembershipForUser"}},
	{Method: "PUT", Path: "/orgs/{org}/public_members/{username}", Endpoints: []string{"orgs.setPublicMembershipForAuthenticatedUser"}},
	{Method: "GET", Path: "/orgs/{org}/rulesets/{ruleset_id}/history", Endpoints: []string{"orgs.getOrgRulesetHistory"}},
	{Method: "GET", Path: "/orgs/{org}/rulesets/{ruleset_id}/history/{version_id}", Endpoints: []string{"orgs.getOrgRulesetVersion"}},
	{Method: "GET", Path: "/orgs/{org}/security-managers", Endpoints: []string{"orgs.listSecurityManagerTeams"}},
	{Method: "DELETE", Path: "/orgs/{org}/security-managers/teams/{team_slug}", Endpoints: []string{"orgs.removeSecurityManagerTeam"}},
	{Method: "PUT", Path: "/orgs/{org}/security-managers/teams/{team_slug}", Endpoints: []string{"orgs.addSecurityManagerTeam"}},
	{Method: "GET", Path: "/orgs/{org}/settings/immutable-releases", Endpoints: []string{"orgs.getImmutableReleasesSettings"}},
	{Method: "PUT", Path: "/orgs/{org}/settings/immutable-releases", Endpoints: []string{"orgs.setImmutableReleasesSettings"}},
	{Method: "GET", Path: "/orgs/{org}/settings/immutable-releases/repositories", Endpoints: []string{"orgs.getImmutableReleasesSettingsRepositories"}},
	{Method: "PUT", Path: "/orgs/{org}/settings/immutable-releases/repositories", Endpoints: []string{"orgs.setImmutableReleasesSettingsRepositories"}},
	{Method: "DELETE", Path: "/orgs/{org}/settings/immutable-releases/repositories/{repository_id}", Endpoints: []string{"orgs.disableSelectedRepositoryImmutableReleasesOrganization"}},
	{Method: "PUT", Path: "/orgs/{org}/settings/immutable-releases/repositories/{repository_id}", Endpoints: []string{"orgs.enableSelectedRepositoryImmutableReleasesOrganization"}},
	{Method: "POST", Path: "/orgs/{org}/{security_product}/{enablement}", Endpoints: []string{"orgs.enableOrDisableSecurityProductOnAllOrgRepos"}},
	{Method: "GET", Path: "/user/memberships/orgs", Endpoints: []string{"orgs.listMembershipsForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/memberships/orgs/{org}", Endpoints: []string{"orgs.getMembershipForAuthenticatedUser"}},
	{Method: "PATCH", Path: "/user/memberships/orgs/{org}", Endpoints: []string{"orgs.updateMembershipForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/orgs", Endpoints: []string{"orgs.listForAuthenticatedUser"}},
	{Method: "GET", Path: "/users/{username}/orgs", Endpoints: []string{"orgs.listForUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// the shared echo response until their handler is written.
var implemented = map[string]http.HandlerFunc{
	"GET /organizations":                        listOrganizations,
	"GET /orgs/{org}":                           getOrganization,
	"GET /orgs/{org}/members":                   listMembers,
	"GET /orgs/{org}/members/{username}":        checkMembershipForUser,
	"GET /orgs/{org}/public_members":            listPublicMembers,
	"GET /orgs/{org}/public_members/{username}": checkPublicMembershipForUser,
	"GET /user/orgs":                            listMyOrganizations,
	"GET /users/{username}/orgs":                listOrganizationsForUser,
}

// Register adds the orgs API group routes to the router.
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
