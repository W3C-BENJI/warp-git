// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package apps contains the boilerplate v2 endpoints for the apps API group.
package apps

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the apps API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/app", Endpoints: []string{"apps.getAuthenticated"}},
	{Method: "POST", Path: "/app-manifests/{code}/conversions", Endpoints: []string{"apps.createFromManifest"}},
	{Method: "GET", Path: "/app/hook/config", Endpoints: []string{"apps.getWebhookConfigForApp"}},
	{Method: "PATCH", Path: "/app/hook/config", Endpoints: []string{"apps.updateWebhookConfigForApp"}},
	{Method: "GET", Path: "/app/hook/deliveries", Endpoints: []string{"apps.listWebhookDeliveries"}},
	{Method: "GET", Path: "/app/hook/deliveries/{delivery_id}", Endpoints: []string{"apps.getWebhookDelivery"}},
	{Method: "POST", Path: "/app/hook/deliveries/{delivery_id}/attempts", Endpoints: []string{"apps.redeliverWebhookDelivery"}},
	{Method: "GET", Path: "/app/installation-requests", Endpoints: []string{"apps.listInstallationRequestsForAuthenticatedApp"}},
	{Method: "GET", Path: "/app/installations", Endpoints: []string{"apps.listInstallations"}},
	{Method: "DELETE", Path: "/app/installations/{installation_id}", Endpoints: []string{"apps.deleteInstallation"}},
	{Method: "GET", Path: "/app/installations/{installation_id}", Endpoints: []string{"apps.getInstallation"}},
	{Method: "POST", Path: "/app/installations/{installation_id}/access_tokens", Endpoints: []string{"apps.createInstallationAccessToken"}},
	{Method: "DELETE", Path: "/app/installations/{installation_id}/suspended", Endpoints: []string{"apps.unsuspendInstallation"}},
	{Method: "PUT", Path: "/app/installations/{installation_id}/suspended", Endpoints: []string{"apps.suspendInstallation"}},
	{Method: "DELETE", Path: "/applications/{client_id}/grant", Endpoints: []string{"apps.deleteAuthorization"}},
	{Method: "DELETE", Path: "/applications/{client_id}/token", Endpoints: []string{"apps.deleteToken"}},
	{Method: "PATCH", Path: "/applications/{client_id}/token", Endpoints: []string{"apps.resetToken"}},
	{Method: "POST", Path: "/applications/{client_id}/token", Endpoints: []string{"apps.checkToken"}},
	{Method: "POST", Path: "/applications/{client_id}/token/scoped", Endpoints: []string{"apps.scopeToken"}},
	{Method: "GET", Path: "/apps/{app_slug}", Endpoints: []string{"apps.getBySlug"}},
	{Method: "GET", Path: "/installation/repositories", Endpoints: []string{"apps.listReposAccessibleToInstallation"}},
	{Method: "DELETE", Path: "/installation/token", Endpoints: []string{"apps.revokeInstallationAccessToken"}},
	{Method: "GET", Path: "/marketplace_listing/accounts/{account_id}", Endpoints: []string{"apps.getSubscriptionPlanForAccount"}},
	{Method: "GET", Path: "/marketplace_listing/plans", Endpoints: []string{"apps.listPlans"}},
	{Method: "GET", Path: "/marketplace_listing/plans/{plan_id}/accounts", Endpoints: []string{"apps.listAccountsForPlan"}},
	{Method: "GET", Path: "/marketplace_listing/stubbed/accounts/{account_id}", Endpoints: []string{"apps.getSubscriptionPlanForAccountStubbed"}},
	{Method: "GET", Path: "/marketplace_listing/stubbed/plans", Endpoints: []string{"apps.listPlansStubbed"}},
	{Method: "GET", Path: "/marketplace_listing/stubbed/plans/{plan_id}/accounts", Endpoints: []string{"apps.listAccountsForPlanStubbed"}},
	{Method: "GET", Path: "/orgs/{org}/installation", Endpoints: []string{"apps.getOrgInstallation"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/installation", Endpoints: []string{"apps.getRepoInstallation"}},
	{Method: "GET", Path: "/user/installations", Endpoints: []string{"apps.listInstallationsForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/installations/{installation_id}/repositories", Endpoints: []string{"apps.listInstallationReposForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/installations/{installation_id}/repositories/{repository_id}", Endpoints: []string{"apps.removeRepoFromInstallation", "apps.removeRepoFromInstallationForAuthenticatedUser"}},
	{Method: "PUT", Path: "/user/installations/{installation_id}/repositories/{repository_id}", Endpoints: []string{"apps.addRepoToInstallation", "apps.addRepoToInstallationForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/marketplace_purchases", Endpoints: []string{"apps.listSubscriptionsForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/marketplace_purchases/stubbed", Endpoints: []string{"apps.listSubscriptionsForAuthenticatedUserStubbed"}},
	{Method: "GET", Path: "/users/{username}/installation", Endpoints: []string{"apps.getUserInstallation"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /app":                               getAuthenticatedApp,
	"GET /app/hook/config":                   getWebhookConfigForApp,
	"GET /app/hook/deliveries":               listWebhookDeliveries,
	"GET /app/hook/deliveries/{delivery_id}": getWebhookDelivery,
	"GET /app/installations":                 listInstallations,
	"GET /apps/{app_slug}":                   getAppBySlug,
	"GET /marketplace_listing/plans":         listPlans,
	"GET /user/installations":                listInstallationsForAuthenticatedUser,
}

// Register adds the apps API group routes to the router.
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
