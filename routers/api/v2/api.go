// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package v2

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/actions"
	"gitea.dev/routers/api/v2/activity"
	"gitea.dev/routers/api/v2/agentautomations"
	"gitea.dev/routers/api/v2/agentmerge"
	"gitea.dev/routers/api/v2/agents"
	"gitea.dev/routers/api/v2/agenttasks"
	"gitea.dev/routers/api/v2/apps"
	"gitea.dev/routers/api/v2/auth"
	"gitea.dev/routers/api/v2/billing"
	"gitea.dev/routers/api/v2/campaigns"
	"gitea.dev/routers/api/v2/checks"
	"gitea.dev/routers/api/v2/classroom"
	"gitea.dev/routers/api/v2/codequality"
	"gitea.dev/routers/api/v2/codescanning"
	"gitea.dev/routers/api/v2/codesecurity"
	"gitea.dev/routers/api/v2/codesofconduct"
	"gitea.dev/routers/api/v2/codespaces"
	"gitea.dev/routers/api/v2/copilot"
	"gitea.dev/routers/api/v2/copilotspaces"
	"gitea.dev/routers/api/v2/credentials"
	"gitea.dev/routers/api/v2/dependabot"
	"gitea.dev/routers/api/v2/dependencygraph"
	"gitea.dev/routers/api/v2/emojis"
	"gitea.dev/routers/api/v2/gists"
	"gitea.dev/routers/api/v2/git"
	"gitea.dev/routers/api/v2/gitignore"
	"gitea.dev/routers/api/v2/graphql"
	"gitea.dev/routers/api/v2/hostedcompute"
	"gitea.dev/routers/api/v2/interactions"
	"gitea.dev/routers/api/v2/issues"
	"gitea.dev/routers/api/v2/licenses"
	"gitea.dev/routers/api/v2/markdown"
	"gitea.dev/routers/api/v2/meta"
	"gitea.dev/routers/api/v2/migrations"
	"gitea.dev/routers/api/v2/oidc"
	"gitea.dev/routers/api/v2/orgs"
	"gitea.dev/routers/api/v2/packages"
	"gitea.dev/routers/api/v2/privateregistries"
	"gitea.dev/routers/api/v2/projects"
	"gitea.dev/routers/api/v2/pulls"
	"gitea.dev/routers/api/v2/ratelimit"
	"gitea.dev/routers/api/v2/reactions"
	"gitea.dev/routers/api/v2/repos"
	"gitea.dev/routers/api/v2/search"
	"gitea.dev/routers/api/v2/secretscanning"
	"gitea.dev/routers/api/v2/securityadvisories"
	"gitea.dev/routers/api/v2/shared"
	"gitea.dev/routers/api/v2/teams"
	"gitea.dev/routers/api/v2/users"
)

func endpointsHandler(w http.ResponseWriter, req *http.Request) {
	shared.WriteJSON(w, http.StatusOK, map[string]any{
		"location":   req.URL.String(),
		"namespaces": Endpoints,
	})
}

func restRoutesHandler(w http.ResponseWriter, req *http.Request) {
	routes := make([]shared.RESTRoute, 0, 1368)
	for _, group := range [][]shared.RESTRoute{
		actions.Routes,
		activity.Routes,
		agentautomations.Routes,
		agentmerge.Routes,
		agents.Routes,
		agenttasks.Routes,
		apps.Routes,
		auth.Routes,
		billing.Routes,
		campaigns.Routes,
		checks.Routes,
		classroom.Routes,
		codequality.Routes,
		codescanning.Routes,
		codesecurity.Routes,
		codesofconduct.Routes,
		codespaces.Routes,
		copilot.Routes,
		copilotspaces.Routes,
		credentials.Routes,
		dependabot.Routes,
		dependencygraph.Routes,
		emojis.Routes,
		gists.Routes,
		git.Routes,
		gitignore.Routes,
		hostedcompute.Routes,
		interactions.Routes,
		issues.Routes,
		licenses.Routes,
		markdown.Routes,
		meta.Routes,
		migrations.Routes,
		oidc.Routes,
		orgs.Routes,
		packages.Routes,
		privateregistries.Routes,
		projects.Routes,
		pulls.Routes,
		ratelimit.Routes,
		reactions.Routes,
		repos.Routes,
		search.Routes,
		secretscanning.Routes,
		securityadvisories.Routes,
		teams.Routes,
		users.Routes,
	} {
		routes = append(routes, group...)
	}
	shared.WriteJSON(w, http.StatusOK, map[string]any{
		"location": req.URL.String(),
		"routes":   routes,
	})
}

// Routes registers all v2 APIs routes to web application.
func Routes() *web.Router {
	m := web.NewRouter()

	m.Get("/endpoints", endpointsHandler)
	m.Get("/rest", restRoutesHandler)

	for _, register := range []func(*web.Router){
		actions.Register,
		activity.Register,
		agentautomations.Register,
		agentmerge.Register,
		agents.Register,
		agenttasks.Register,
		apps.Register,
		auth.Register,
		billing.Register,
		campaigns.Register,
		checks.Register,
		classroom.Register,
		codequality.Register,
		codescanning.Register,
		codesecurity.Register,
		codesofconduct.Register,
		codespaces.Register,
		copilot.Register,
		copilotspaces.Register,
		credentials.Register,
		dependabot.Register,
		dependencygraph.Register,
		emojis.Register,
		gists.Register,
		git.Register,
		gitignore.Register,
		graphql.Register,
		hostedcompute.Register,
		interactions.Register,
		issues.Register,
		licenses.Register,
		markdown.Register,
		meta.Register,
		migrations.Register,
		oidc.Register,
		orgs.Register,
		packages.Register,
		privateregistries.Register,
		projects.Register,
		pulls.Register,
		ratelimit.Register,
		reactions.Register,
		repos.Register,
		search.Register,
		secretscanning.Register,
		securityadvisories.Register,
		teams.Register,
		users.Register,
	} {
		register(m)
	}

	m.NotFound(func(w http.ResponseWriter, req *http.Request) {
		shared.WriteJSON(w, http.StatusNotFound, map[string]string{
			"method":   req.Method,
			"location": req.URL.String(),
		})
	})
	return m
}
