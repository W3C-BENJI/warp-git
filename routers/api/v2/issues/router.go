// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package issues implements the issues API group.
package issues

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the issues API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/issues", Endpoints: []string{"issues.list"}},
	{Method: "GET", Path: "/orgs/{org}/issues", Endpoints: []string{"issues.listForOrg"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/assignees", Endpoints: []string{"issues.listAssignees"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/assignees/{assignee}", Endpoints: []string{"issues.checkUserCanBeAssigned"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues", Endpoints: []string{"issues.listForRepo"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues", Endpoints: []string{"issues.create"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/comments", Endpoints: []string{"issues.listCommentsForRepo"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/comments/{comment_id}", Endpoints: []string{"issues.deleteComment"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/comments/{comment_id}", Endpoints: []string{"issues.getComment"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/issues/comments/{comment_id}", Endpoints: []string{"issues.updateComment"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/comments/{comment_id}/pin", Endpoints: []string{"issues.unpinComment"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/issues/comments/{comment_id}/pin", Endpoints: []string{"issues.pinComment"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/events", Endpoints: []string{"issues.listEventsForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/events/{event_id}", Endpoints: []string{"issues.getEvent"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}", Endpoints: []string{"issues.get"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/issues/{issue_number}", Endpoints: []string{"issues.update"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/artifacts", Endpoints: []string{"issues.listIssueArtifacts"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/{issue_number}/artifacts", Endpoints: []string{"issues.createIssueArtifact"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/{issue_number}/artifacts/{artifact_number}", Endpoints: []string{"issues.deleteIssueArtifact"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/artifacts/{artifact_number}", Endpoints: []string{"issues.getIssueArtifact"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/issues/{issue_number}/artifacts/{artifact_number}", Endpoints: []string{"issues.updateIssueArtifact"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/{issue_number}/assignees", Endpoints: []string{"issues.removeAssignees"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/{issue_number}/assignees", Endpoints: []string{"issues.addAssignees"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/assignees/{assignee}", Endpoints: []string{"issues.checkUserCanBeAssignedToIssue"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/comments", Endpoints: []string{"issues.listComments"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/{issue_number}/comments", Endpoints: []string{"issues.createComment"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/dependencies/blocked_by", Endpoints: []string{"issues.listDependenciesBlockedBy"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/{issue_number}/dependencies/blocked_by", Endpoints: []string{"issues.addBlockedByDependency"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/{issue_number}/dependencies/blocked_by/{issue_id}", Endpoints: []string{"issues.removeDependencyBlockedBy"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/dependencies/blocking", Endpoints: []string{"issues.listDependenciesBlocking"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/events", Endpoints: []string{"issues.listEvents"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/issue-field-values", Endpoints: []string{"issues.listIssueFieldValuesForIssue"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/{issue_number}/issue-field-values", Endpoints: []string{"issues.addIssueFieldValues"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/issues/{issue_number}/issue-field-values", Endpoints: []string{"issues.setIssueFieldValues"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/{issue_number}/issue-field-values/{issue_field_id}", Endpoints: []string{"issues.deleteIssueFieldValue"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/{issue_number}/labels", Endpoints: []string{"issues.removeAllLabels"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/labels", Endpoints: []string{"issues.listLabelsOnIssue"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/{issue_number}/labels", Endpoints: []string{"issues.addLabels"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/issues/{issue_number}/labels", Endpoints: []string{"issues.setLabels"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/{issue_number}/labels/{name}", Endpoints: []string{"issues.removeLabel"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/{issue_number}/lock", Endpoints: []string{"issues.unlock"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/issues/{issue_number}/lock", Endpoints: []string{"issues.lock"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/parent", Endpoints: []string{"issues.getParent"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/relates_to", Endpoints: []string{"issues.listRelatesTo"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/{issue_number}/relates_to", Endpoints: []string{"issues.addRelatesTo"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/{issue_number}/relates_to/{issue_id}", Endpoints: []string{"issues.removeRelatesTo"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/issues/{issue_number}/sub_issue", Endpoints: []string{"issues.removeSubIssue"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/sub_issues", Endpoints: []string{"issues.listSubIssues"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/{issue_number}/sub_issues", Endpoints: []string{"issues.addSubIssue"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/issues/{issue_number}/sub_issues/priority", Endpoints: []string{"issues.reprioritizeSubIssue"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/suggestions", Endpoints: []string{"issues.listSuggestions"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/{issue_number}/suggestions/{suggestion_id}/approve", Endpoints: []string{"issues.approveSuggestion"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/issues/{issue_number}/suggestions/{suggestion_id}/dismiss", Endpoints: []string{"issues.dismissSuggestion"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/issues/{issue_number}/timeline", Endpoints: []string{"issues.listEventsForTimeline"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/labels", Endpoints: []string{"issues.listLabelsForRepo"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/labels", Endpoints: []string{"issues.createLabel"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/labels/{name}", Endpoints: []string{"issues.deleteLabel"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/labels/{name}", Endpoints: []string{"issues.getLabel"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/labels/{name}", Endpoints: []string{"issues.updateLabel"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/milestones", Endpoints: []string{"issues.listMilestones"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/milestones", Endpoints: []string{"issues.createMilestone"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/milestones/{milestone_number}", Endpoints: []string{"issues.deleteMilestone"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/milestones/{milestone_number}", Endpoints: []string{"issues.getMilestone"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/milestones/{milestone_number}", Endpoints: []string{"issues.updateMilestone"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/milestones/{milestone_number}/labels", Endpoints: []string{"issues.listLabelsForMilestone"}},
	{Method: "GET", Path: "/user/issues", Endpoints: []string{"issues.listForAuthenticatedUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep the
// shared echo response until their handler is written.
var implemented = map[string]http.HandlerFunc{
	"GET /repos/{owner}/{repo}/issues":                         listIssues,
	"GET /repos/{owner}/{repo}/issues/comments":                listCommentsForRepo,
	"GET /repos/{owner}/{repo}/issues/{issue_number}":          getIssue,
	"GET /repos/{owner}/{repo}/issues/{issue_number}/comments": listComments,
	"GET /repos/{owner}/{repo}/labels":                         listLabels,
	"GET /repos/{owner}/{repo}/labels/{name}":                  getLabel,
	"GET /repos/{owner}/{repo}/milestones":                     listMilestones,
	"GET /repos/{owner}/{repo}/milestones/{milestone_number}":  getMilestone,
}

// Register adds the issues API group routes to the router.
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
