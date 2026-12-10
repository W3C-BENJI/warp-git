// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package teams contains the boilerplate v2 endpoints for the teams API group.
package teams

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the teams API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/teams", Endpoints: []string{"teams.list"}},
	{Method: "POST", Path: "/orgs/{org}/teams", Endpoints: []string{"teams.create"}},
	{Method: "DELETE", Path: "/orgs/{org}/teams/{team_slug}", Endpoints: []string{"teams.deleteInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}", Endpoints: []string{"teams.getByName"}},
	{Method: "PATCH", Path: "/orgs/{org}/teams/{team_slug}", Endpoints: []string{"teams.updateInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/discussions", Endpoints: []string{"teams.listDiscussionsInOrg"}},
	{Method: "POST", Path: "/orgs/{org}/teams/{team_slug}/discussions", Endpoints: []string{"teams.createDiscussionInOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}", Endpoints: []string{"teams.deleteDiscussionInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}", Endpoints: []string{"teams.getDiscussionInOrg"}},
	{Method: "PATCH", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}", Endpoints: []string{"teams.updateDiscussionInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/comments", Endpoints: []string{"teams.listDiscussionCommentsInOrg"}},
	{Method: "POST", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/comments", Endpoints: []string{"teams.createDiscussionCommentInOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/comments/{comment_number}", Endpoints: []string{"teams.deleteDiscussionCommentInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/comments/{comment_number}", Endpoints: []string{"teams.getDiscussionCommentInOrg"}},
	{Method: "PATCH", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/comments/{comment_number}", Endpoints: []string{"teams.updateDiscussionCommentInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/invitations", Endpoints: []string{"teams.listPendingInvitationsInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/members", Endpoints: []string{"teams.listMembersInOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/teams/{team_slug}/memberships/{username}", Endpoints: []string{"teams.removeMembershipForUserInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/memberships/{username}", Endpoints: []string{"teams.getMembershipForUserInOrg"}},
	{Method: "PUT", Path: "/orgs/{org}/teams/{team_slug}/memberships/{username}", Endpoints: []string{"teams.addOrUpdateMembershipForUserInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/projects", Endpoints: []string{"teams.listProjectsInOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/teams/{team_slug}/projects/{project_id}", Endpoints: []string{"teams.removeProjectInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/projects/{project_id}", Endpoints: []string{"teams.checkPermissionsForProjectInOrg"}},
	{Method: "PUT", Path: "/orgs/{org}/teams/{team_slug}/projects/{project_id}", Endpoints: []string{"teams.addOrUpdateProjectPermissionsInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/repos", Endpoints: []string{"teams.listReposInOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/teams/{team_slug}/repos/{owner}/{repo}", Endpoints: []string{"teams.removeRepoInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/repos/{owner}/{repo}", Endpoints: []string{"teams.checkPermissionsForRepoInOrg"}},
	{Method: "PUT", Path: "/orgs/{org}/teams/{team_slug}/repos/{owner}/{repo}", Endpoints: []string{"teams.addOrUpdateRepoPermissionsInOrg"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/teams", Endpoints: []string{"teams.listChildInOrg"}},
	{Method: "DELETE", Path: "/teams/{team_id}", Endpoints: []string{"teams.deleteLegacy"}},
	{Method: "GET", Path: "/teams/{team_id}", Endpoints: []string{"teams.getLegacy"}},
	{Method: "PATCH", Path: "/teams/{team_id}", Endpoints: []string{"teams.updateLegacy"}},
	{Method: "GET", Path: "/teams/{team_id}/invitations", Endpoints: []string{"teams.listPendingInvitationsLegacy"}},
	{Method: "GET", Path: "/teams/{team_id}/members", Endpoints: []string{"teams.listMembersLegacy"}},
	{Method: "DELETE", Path: "/teams/{team_id}/members/{username}", Endpoints: []string{"teams.removeMemberLegacy"}},
	{Method: "GET", Path: "/teams/{team_id}/members/{username}", Endpoints: []string{"teams.getMemberLegacy"}},
	{Method: "PUT", Path: "/teams/{team_id}/members/{username}", Endpoints: []string{"teams.addMemberLegacy"}},
	{Method: "DELETE", Path: "/teams/{team_id}/memberships/{username}", Endpoints: []string{"teams.removeMembershipForUserLegacy"}},
	{Method: "GET", Path: "/teams/{team_id}/memberships/{username}", Endpoints: []string{"teams.getMembershipForUserLegacy"}},
	{Method: "PUT", Path: "/teams/{team_id}/memberships/{username}", Endpoints: []string{"teams.addOrUpdateMembershipForUserLegacy"}},
	{Method: "GET", Path: "/teams/{team_id}/projects", Endpoints: []string{"teams.listProjectsLegacy"}},
	{Method: "DELETE", Path: "/teams/{team_id}/projects/{project_id}", Endpoints: []string{"teams.removeProjectLegacy"}},
	{Method: "GET", Path: "/teams/{team_id}/projects/{project_id}", Endpoints: []string{"teams.checkPermissionsForProjectLegacy"}},
	{Method: "PUT", Path: "/teams/{team_id}/projects/{project_id}", Endpoints: []string{"teams.addOrUpdateProjectPermissionsLegacy"}},
	{Method: "GET", Path: "/teams/{team_id}/repos", Endpoints: []string{"teams.listReposLegacy"}},
	{Method: "DELETE", Path: "/teams/{team_id}/repos/{owner}/{repo}", Endpoints: []string{"teams.removeRepoLegacy"}},
	{Method: "GET", Path: "/teams/{team_id}/repos/{owner}/{repo}", Endpoints: []string{"teams.checkPermissionsForRepoLegacy"}},
	{Method: "PUT", Path: "/teams/{team_id}/repos/{owner}/{repo}", Endpoints: []string{"teams.addOrUpdateRepoPermissionsLegacy"}},
	{Method: "GET", Path: "/teams/{team_id}/teams", Endpoints: []string{"teams.listChildLegacy"}},
	{Method: "GET", Path: "/user/teams", Endpoints: []string{"teams.listForAuthenticatedUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/teams":                         listTeams,
	"GET /orgs/{org}/teams/{team_slug}":             getTeam,
	"GET /orgs/{org}/teams/{team_slug}/invitations": listTeamInvitations,
	"GET /orgs/{org}/teams/{team_slug}/members":     listTeamMembers,
	"GET /orgs/{org}/teams/{team_slug}/repos":       listTeamRepos,
	"GET /teams/{team_id}":                          getTeamLegacy,
	"GET /teams/{team_id}/members":                  listTeamMembersLegacy,
	"GET /user/teams":                               listUserTeams,
}

// Register adds the teams API group routes to the router.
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
