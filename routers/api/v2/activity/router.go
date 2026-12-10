// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package activity contains the boilerplate v2 endpoints for the activity API group.
package activity

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the activity API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/events", Endpoints: []string{"activity.listPublicEvents"}},
	{Method: "GET", Path: "/feeds", Endpoints: []string{"activity.getFeeds"}},
	{Method: "GET", Path: "/networks/{owner}/{repo}/events", Endpoints: []string{"activity.listPublicEventsForRepoNetwork"}},
	{Method: "GET", Path: "/notifications", Endpoints: []string{"activity.listNotificationsForAuthenticatedUser"}},
	{Method: "PUT", Path: "/notifications", Endpoints: []string{"activity.markNotificationsAsRead"}},
	{Method: "DELETE", Path: "/notifications/threads/{thread_id}", Endpoints: []string{"activity.markThreadAsDone"}},
	{Method: "GET", Path: "/notifications/threads/{thread_id}", Endpoints: []string{"activity.getThread"}},
	{Method: "PATCH", Path: "/notifications/threads/{thread_id}", Endpoints: []string{"activity.markThreadAsRead"}},
	{Method: "DELETE", Path: "/notifications/threads/{thread_id}/subscription", Endpoints: []string{"activity.deleteThreadSubscription"}},
	{Method: "GET", Path: "/notifications/threads/{thread_id}/subscription", Endpoints: []string{"activity.getThreadSubscriptionForAuthenticatedUser"}},
	{Method: "PUT", Path: "/notifications/threads/{thread_id}/subscription", Endpoints: []string{"activity.setThreadSubscription"}},
	{Method: "GET", Path: "/orgs/{org}/events", Endpoints: []string{"activity.listPublicOrgEvents"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/events", Endpoints: []string{"activity.listRepoEvents"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/notifications", Endpoints: []string{"activity.listRepoNotificationsForAuthenticatedUser"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/notifications", Endpoints: []string{"activity.markRepoNotificationsAsRead"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/stargazers", Endpoints: []string{"activity.listStargazersForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/stargazers/count", Endpoints: []string{"activity.getStargazerCountForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/stargazers/history", Endpoints: []string{"activity.getStargazerHistoryForRepo"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/subscribers", Endpoints: []string{"activity.listWatchersForRepo"}},
	{Method: "DELETE", Path: "/repos/{owner}/{repo}/subscription", Endpoints: []string{"activity.deleteRepoSubscription"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/subscription", Endpoints: []string{"activity.getRepoSubscription"}},
	{Method: "PUT", Path: "/repos/{owner}/{repo}/subscription", Endpoints: []string{"activity.setRepoSubscription"}},
	{Method: "GET", Path: "/user/starred", Endpoints: []string{"activity.listReposStarredByAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/starred/{owner}/{repo}", Endpoints: []string{"activity.unstarRepoForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/starred/{owner}/{repo}", Endpoints: []string{"activity.checkRepoIsStarredByAuthenticatedUser"}},
	{Method: "PUT", Path: "/user/starred/{owner}/{repo}", Endpoints: []string{"activity.starRepoForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/subscriptions", Endpoints: []string{"activity.listWatchedReposForAuthenticatedUser"}},
	{Method: "GET", Path: "/users/{username}/events", Endpoints: []string{"activity.listEventsForAuthenticatedUser"}},
	{Method: "GET", Path: "/users/{username}/events/orgs/{org}", Endpoints: []string{"activity.listOrgEventsForAuthenticatedUser"}},
	{Method: "GET", Path: "/users/{username}/events/public", Endpoints: []string{"activity.listPublicEventsForUser"}},
	{Method: "GET", Path: "/users/{username}/received_events", Endpoints: []string{"activity.listReceivedEventsForUser"}},
	{Method: "GET", Path: "/users/{username}/received_events/public", Endpoints: []string{"activity.listReceivedPublicEventsForUser"}},
	{Method: "GET", Path: "/users/{username}/starred", Endpoints: []string{"activity.listReposStarredByUser"}},
	{Method: "GET", Path: "/users/{username}/subscriptions", Endpoints: []string{"activity.listReposWatchedByUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /events":                            listPublicEvents,
	"GET /feeds":                             getFeeds,
	"GET /networks/{owner}/{repo}/events":    listPublicEventsForRepoNetwork,
	"GET /notifications":                     listNotificationsForAuthenticatedUser,
	"GET /notifications/threads/{thread_id}": getThread,
	"GET /repos/{owner}/{repo}/events":       listRepoEvents,
	"GET /repos/{owner}/{repo}/stargazers":   listStargazersForRepo,
	"GET /users/{username}/starred":          listReposStarredByUser,
}

// Register adds the activity API group routes to the router.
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
