// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package reactions contains the boilerplate v2 endpoints for the reactions API group.
package reactions

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the reactions API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/comments/{comment_number}/reactions", Endpoints: []string{"reactions.listForTeamDiscussionCommentInOrg"}},
	{Method: "POST", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/comments/{comment_number}/reactions", Endpoints: []string{"reactions.createForTeamDiscussionCommentInOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/comments/{comment_number}/reactions/{reaction_id}", Endpoints: []string{"reactions.deleteForTeamDiscussionComment"}},
	{Method: "GET", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/reactions", Endpoints: []string{"reactions.listForTeamDiscussionInOrg"}},
	{Method: "POST", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/reactions", Endpoints: []string{"reactions.createForTeamDiscussionInOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/reactions/{reaction_id}", Endpoints: []string{"reactions.deleteForTeamDiscussion"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/comments/{comment_id}/reactions", Endpoints: []string{"reactions.listForCommitComment"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/comments/{comment_id}/reactions", Endpoints: []string{"reactions.createForCommitComment"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/comments/{comment_id}/reactions/{reaction_id}", Endpoints: []string{"reactions.deleteForCommitComment"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/comments/{comment_id}/reactions", Endpoints: []string{"reactions.listForIssueComment"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/comments/{comment_id}/reactions", Endpoints: []string{"reactions.createForIssueComment"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/comments/{comment_id}/reactions/{reaction_id}", Endpoints: []string{"reactions.deleteForIssueComment"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/reactions", Endpoints: []string{"reactions.listForIssue"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/{issue_number}/reactions", Endpoints: []string{"reactions.createForIssue"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/{issue_number}/reactions/{reaction_id}", Endpoints: []string{"reactions.deleteForIssue"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/comments/{comment_id}/reactions", Endpoints: []string{"reactions.listForPullRequestReviewComment"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/pulls/comments/{comment_id}/reactions", Endpoints: []string{"reactions.createForPullRequestReviewComment"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/pulls/comments/{comment_id}/reactions/{reaction_id}", Endpoints: []string{"reactions.deleteForPullRequestComment"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/releases/{release_id}/reactions", Endpoints: []string{"reactions.listForRelease"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/releases/{release_id}/reactions", Endpoints: []string{"reactions.createForRelease"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/releases/{release_id}/reactions/{reaction_id}", Endpoints: []string{"reactions.deleteForRelease"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/comments/{comment_number}/reactions": listTeamDiscussionCommentReactions,
	"GET /orgs/{org}/teams/{team_slug}/discussions/{discussion_number}/reactions":                           listTeamDiscussionReactions,
	"GET /repos/{owner}/{repo}/comments/{comment_id}/reactions":                                             listCommitCommentReactions,
	"GET /repos/{owner}/{repo}/issues/comments/{comment_id}/reactions":                                      listIssueCommentReactions,
	"GET /repos/{owner}/{repo}/issues/{issue_number}/reactions":                                             listIssueReactions,
	"GET /repos/{owner}/{repo}/pulls/comments/{comment_id}/reactions":                                       listPullRequestReviewCommentReactions,
	"GET /repos/{owner}/{repo}/releases/{release_id}/reactions":                                             listReleaseReactions,
}

// Register adds the reactions API group routes to the router.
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
