// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package checks contains the boilerplate v2 endpoints for the checks API group.
package checks

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the checks API group.
var Routes = []shared.RESTRoute{
	{Method: "POST", Path: "/repos/{owner}/{repo}/check-runs", Endpoints: []string{"checks.create"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/check-runs/{check_run_id}", Endpoints: []string{"checks.get"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/check-runs/{check_run_id}", Endpoints: []string{"checks.update"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/check-runs/{check_run_id}/annotations", Endpoints: []string{"checks.listAnnotations"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/check-runs/{check_run_id}/rerequest", Endpoints: []string{"checks.rerequestRun"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/check-suites", Endpoints: []string{"checks.createSuite"}},
	{Method: "PATCH", Path: "/repos/{owner}/{repo}/check-suites/preferences", Endpoints: []string{"checks.setSuitesPreferences"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/check-suites/{check_suite_id}", Endpoints: []string{"checks.getSuite"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/check-suites/{check_suite_id}/check-runs", Endpoints: []string{"checks.listForSuite"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/check-suites/{check_suite_id}/rerequest", Endpoints: []string{"checks.rerequestSuite"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/commits/{ref}/check-runs", Endpoints: []string{"checks.listForRef"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/commits/{ref}/check-suites", Endpoints: []string{"checks.listSuitesForRef"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /repos/{owner}/{repo}/check-runs/{check_run_id}":                getCheckRun,
	"GET /repos/{owner}/{repo}/check-runs/{check_run_id}/annotations":    listCheckRunAnnotations,
	"GET /repos/{owner}/{repo}/check-suites/{check_suite_id}":            getCheckSuite,
	"GET /repos/{owner}/{repo}/check-suites/{check_suite_id}/check-runs": listCheckRunsForSuite,
	"GET /repos/{owner}/{repo}/commits/{ref}/check-runs":                 listCheckRunsForRef,
	"GET /repos/{owner}/{repo}/commits/{ref}/check-suites":               listCheckSuitesForRef,
}

// Register adds the checks API group routes to the router.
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
