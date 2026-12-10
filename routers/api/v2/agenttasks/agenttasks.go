// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package agenttasks contains the boilerplate v2 endpoints for the agenttasks API group.
package agenttasks

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the agenttasks API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/tasks", Endpoints: []string{"agenttasks.listTasksForRepo"}},
	{Method: "POST", Path: "/agents/repos/{owner}/{repo}/tasks", Endpoints: []string{"agenttasks.createTaskInRepo"}},
	{Method: "GET", Path: "/agents/repos/{owner}/{repo}/tasks/{task_id}", Endpoints: []string{"agenttasks.getTaskByRepoAndId"}},
	{Method: "GET", Path: "/agents/resource/{resource_type}/{resource_id}", Endpoints: []string{"agenttasks.listSessionsForResource"}},
	{Method: "GET", Path: "/agents/sessions", Endpoints: []string{"agenttasks.listSessions"}},
	{Method: "GET", Path: "/agents/sessions/{session_id}", Endpoints: []string{"agenttasks.getSession"}},
	{Method: "GET", Path: "/agents/sessions/{session_id}/logs", Endpoints: []string{"agenttasks.getSessionLogs"}},
	{Method: "POST", Path: "/agents/swe/v1/jobs/{owner}/{repo}", Endpoints: []string{"agenttasks.createJob"}},
	{Method: "GET", Path: "/agents/swe/v1/jobs/{owner}/{repo}/{job_id}", Endpoints: []string{"agenttasks.getJob"}},
	{Method: "GET", Path: "/agents/tasks", Endpoints: []string{"agenttasks.listTasks"}},
	{Method: "GET", Path: "/agents/tasks/{task_id}", Endpoints: []string{"agenttasks.getTaskById"}},
}

// Register adds the agenttasks API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
