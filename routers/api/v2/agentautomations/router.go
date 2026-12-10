// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package agentautomations contains the boilerplate v2 endpoints for the agentautomations API group.
package agentautomations

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the agentautomations API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/agents/automations", Endpoints: []string{"agentautomations.listAutomations"}},
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/automation-tags", Endpoints: []string{"agentautomations.listRepoAutomationTags"}},
	{Method: "POST", Path: "/agents/repos/{owner}/{repo}/automation-tags", Endpoints: []string{"agentautomations.createRepoAutomationTag"}},
	{Method: "DELETE", Path: "/agents/repos/{owner}/{repo}/automation-tags/{tag_id}", Endpoints: []string{"agentautomations.deleteRepoAutomationTag"}},
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/automation-tags/{tag_id}", Endpoints: []string{"agentautomations.getRepoAutomationTag"}},
	{Method: "PATCH", Path: "/agents/repos/{owner}/{repo}/automation-tags/{tag_id}", Endpoints: []string{"agentautomations.updateRepoAutomationTag"}},
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/automations", Endpoints: []string{"agentautomations.listRepoAutomations"}},
	{Method: "POST", Path: "/agents/repos/{owner}/{repo}/automations", Endpoints: []string{"agentautomations.createRepoAutomation"}},
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/automations/available-tools", Endpoints: []string{"agentautomations.listAvailableRepoAutomationTools"}},
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/automations/available-triggers", Endpoints: []string{"agentautomations.listAvailableRepoAutomationTriggers"}},
	{Method: "DELETE", Path: "/agents/repos/{owner}/{repo}/automations/{automation_id}", Endpoints: []string{"agentautomations.deleteRepoAutomation"}},
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/automations/{automation_id}", Endpoints: []string{"agentautomations.getRepoAutomation"}},
	{Method: "PATCH", Path: "/agents/repos/{owner}/{repo}/automations/{automation_id}", Endpoints: []string{"agentautomations.editRepoAutomation"}},
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/automations/{automation_id}/revisions", Endpoints: []string{"agentautomations.listAutomationRevisions"}},
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/automations/{automation_id}/revisions/{revision_id}", Endpoints: []string{"agentautomations.getAutomationRevision"}},
	{Method: "DELETE", Path: "/agents/repos/{owner}/{repo}/automations/{automation_id}/tags/{tag_id}", Endpoints: []string{"agentautomations.detachAutomationTag"}},
	{Method: "PUT", Path: "/agents/repos/{owner}/{repo}/automations/{automation_id}/tags/{tag_id}", Endpoints: []string{"agentautomations.attachAutomationTag"}},
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/automations/{automation_id}/tasks", Endpoints: []string{"agentautomations.listRepoAutomationTasks"}},
	{Method: "POST", Path: "/agents/repos/{owner}/{repo}/automations/{automation_id}/tasks", Endpoints: []string{"agentautomations.createRepoAutomationTask"}},
}

// implemented maps a route to its controller. Routes without an entry keep the
// shared echo response until their handler is written.
var implemented = map[string]http.HandlerFunc{
	"GET /agents/automations":                                                              listAutomations,
	"GET /agents/repos/{owner}/{repo}/automation-tags":                                     listRepoAutomationTags,
	"GET /agents/repos/{owner}/{repo}/automation-tags/{tag_id}":                            getRepoAutomationTag,
	"GET /agents/repos/{owner}/{repo}/automations":                                         listRepoAutomations,
	"GET /agents/repos/{owner}/{repo}/automations/{automation_id}":                         getRepoAutomation,
	"GET /agents/repos/{owner}/{repo}/automations/{automation_id}/revisions":               listAutomationRevisions,
	"GET /agents/repos/{owner}/{repo}/automations/{automation_id}/revisions/{revision_id}": getAutomationRevision,
	"GET /agents/repos/{owner}/{repo}/automations/{automation_id}/tasks":                   listRepoAutomationTasks,
}

// Register adds the agentautomations API group routes to the router.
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
