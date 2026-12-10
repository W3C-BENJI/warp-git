// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package pulls contains the boilerplate v2 endpoints for the pulls API group.
package pulls

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the pulls API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls", Endpoints: []string{"pulls.list"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/pulls", Endpoints: []string{"pulls.create"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/comments", Endpoints: []string{"pulls.listReviewCommentsForRepo"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/pulls/comments/{comment_id}", Endpoints: []string{"pulls.deleteReviewComment"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/comments/{comment_id}", Endpoints: []string{"pulls.getReviewComment"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/pulls/comments/{comment_id}", Endpoints: []string{"pulls.updateReviewComment"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/{pull_number}", Endpoints: []string{"pulls.get"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/pulls/{pull_number}", Endpoints: []string{"pulls.update"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/comments", Endpoints: []string{"pulls.listReviewComments"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/comments", Endpoints: []string{"pulls.createReviewComment"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/comments/{comment_id}/replies", Endpoints: []string{"pulls.createReplyForReviewComment"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/commits", Endpoints: []string{"pulls.listCommits"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/copilot-code-review", Endpoints: []string{"pulls.requestCopilotCodeReview"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/files", Endpoints: []string{"pulls.listFiles"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/merge", Endpoints: []string{"pulls.checkIfMerged"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/merge", Endpoints: []string{"pulls.merge"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/merge-async", Endpoints: []string{"pulls.mergeAsync"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/merge-async/{uuid}", Endpoints: []string{"pulls.getMergeAsyncResult"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/requested_reviewers", Endpoints: []string{"pulls.removeRequestedReviewers"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/requested_reviewers", Endpoints: []string{"pulls.listRequestedReviewers"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/requested_reviewers", Endpoints: []string{"pulls.requestReviewers"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/requested_reviewers/rerequest", Endpoints: []string{"pulls.rerequestReviewers"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/reviews", Endpoints: []string{"pulls.listReviews"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/reviews", Endpoints: []string{"pulls.createReview"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/reviews/{review_id}", Endpoints: []string{"pulls.deletePendingReview"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/reviews/{review_id}", Endpoints: []string{"pulls.getReview"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/reviews/{review_id}", Endpoints: []string{"pulls.updateReview"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/reviews/{review_id}/comments", Endpoints: []string{"pulls.listCommentsForReview"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/reviews/{review_id}/dismissals", Endpoints: []string{"pulls.dismissReview"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/reviews/{review_id}/events", Endpoints: []string{"pulls.submitReview"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/pulls/{pull_number}/update-branch", Endpoints: []string{"pulls.updateBranch"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/stacks", Endpoints: []string{"pulls.list"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/stacks", Endpoints: []string{"pulls.create"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/stacks/{stack_number}", Endpoints: []string{"pulls.get"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/stacks/{stack_number}/add", Endpoints: []string{"pulls.add"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/stacks/{stack_number}/unstack", Endpoints: []string{"pulls.unstack"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// the shared echo response until their handler is written.
var implemented = map[string]http.HandlerFunc{
	"GET /repos/{owner}/{repo}/pulls":                        listPullRequests,
	"GET /repos/{owner}/{repo}/pulls/{pull_number}":          getPullRequest,
	"GET /repos/{owner}/{repo}/pulls/{pull_number}/reviews":  listReviews,
	"GET /repos/{owner}/{repo}/pulls/{pull_number}/comments": listReviewComments,
	"GET /repos/{owner}/{repo}/pulls/{pull_number}/commits":  listCommits,
	"GET /repos/{owner}/{repo}/pulls/{pull_number}/files":    listFiles,
}

// Register adds the pulls API group routes to the router.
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
