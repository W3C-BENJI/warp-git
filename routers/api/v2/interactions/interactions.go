// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package interactions contains the boilerplate v2 endpoints for the interactions API group.
package interactions

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the interactions API group.
var Routes = []shared.RESTRoute{
	{Method: "DELETE", Path: "/orgs/{org}/interaction-limits", Endpoints: []string{"interactions.removeRestrictionsForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/interaction-limits", Endpoints: []string{"interactions.getRestrictionsForOrg"}},
	{Method: "PUT", Path: "/orgs/{org}/interaction-limits", Endpoints: []string{"interactions.setRestrictionsForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/interaction-limits/pulls/creation-cap", Endpoints: []string{"interactions.getPullRequestCreationCapForOrg"}},
	{Method: "PATCH", Path: "/orgs/{org}/interaction-limits/pulls/creation-cap", Endpoints: []string{"interactions.updatePullRequestCreationCapForOrg"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/interaction-limits", Endpoints: []string{"interactions.removeRestrictionsForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/interaction-limits", Endpoints: []string{"interactions.getRestrictionsForRepo"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/interaction-limits", Endpoints: []string{"interactions.setRestrictionsForRepo"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/interaction-limits/pulls/bypass-list", Endpoints: []string{"interactions.removePullRequestBypassListForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/interaction-limits/pulls/bypass-list", Endpoints: []string{"interactions.getPullRequestBypassListForRepo"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/interaction-limits/pulls/bypass-list", Endpoints: []string{"interactions.setPullRequestBypassListForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/interaction-limits/pulls/creation-cap", Endpoints: []string{"interactions.getPullRequestCreationCapForRepo"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/interaction-limits/pulls/creation-cap", Endpoints: []string{"interactions.updatePullRequestCreationCapForRepo"}},
	{Method: "DELETE", Path: "/user/interaction-limits", Endpoints: []string{"interactions.removeRestrictionsForAuthenticatedUser", "interactions.removeRestrictionsForYourPublicRepos"}},
	{Method: "GET", Path: "/user/interaction-limits", Endpoints: []string{"interactions.getRestrictionsForAuthenticatedUser", "interactions.getRestrictionsForYourPublicRepos"}},
	{Method: "PUT", Path: "/user/interaction-limits", Endpoints: []string{"interactions.setRestrictionsForAuthenticatedUser", "interactions.setRestrictionsForYourPublicRepos"}},
}

// Register adds the interactions API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
