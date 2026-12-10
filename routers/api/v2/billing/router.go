// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package billing contains the boilerplate v2 endpoints for the billing API group.
package billing

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the billing API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/organizations/{org}/settings/billing/ai_credit/usage", Endpoints: []string{"billing.getGithubBillingAiCreditUsageReportOrg"}},
	{Method: "GET", Path: "/organizations/{org}/settings/billing/budgets", Endpoints: []string{"billing.getAllBudgetsOrg"}},
	{Method: "POST", Path: "/organizations/{org}/settings/billing/budgets", Endpoints: []string{"billing.createOrganizationBudget"}},
	{Method: "DELETE", Path: "/organizations/{org}/settings/billing/budgets/{budget_id}", Endpoints: []string{"billing.deleteBudgetOrg"}},
	{Method: "GET", Path: "/organizations/{org}/settings/billing/budgets/{budget_id}", Endpoints: []string{"billing.getBudgetOrg"}},
	{Method: "PATCH", Path: "/organizations/{org}/settings/billing/budgets/{budget_id}", Endpoints: []string{"billing.updateBudgetOrg"}},
	{Method: "GET", Path: "/organizations/{org}/settings/billing/premium_request/usage", Endpoints: []string{"billing.getGithubBillingPremiumRequestUsageReportOrg"}},
	{Method: "GET", Path: "/organizations/{org}/settings/billing/usage", Endpoints: []string{"billing.getGithubBillingUsageReportOrg"}},
	{Method: "GET", Path: "/organizations/{org}/settings/billing/usage/summary", Endpoints: []string{"billing.getGithubBillingUsageSummaryReportOrg"}},
	{Method: "GET", Path: "/orgs/{org}/settings/billing/actions", Endpoints: []string{"billing.getGithubActionsBillingOrg"}},
	{Method: "GET", Path: "/orgs/{org}/settings/billing/packages", Endpoints: []string{"billing.getGithubPackagesBillingOrg"}},
	{Method: "GET", Path: "/orgs/{org}/settings/billing/shared-storage", Endpoints: []string{"billing.getSharedStorageBillingOrg"}},
	{Method: "GET", Path: "/users/{username}/settings/billing/actions", Endpoints: []string{"billing.getGithubActionsBillingUser"}},
	{Method: "GET", Path: "/users/{username}/settings/billing/ai_credit/usage", Endpoints: []string{"billing.getGithubBillingAiCreditUsageReportUser"}},
	{Method: "GET", Path: "/users/{username}/settings/billing/packages", Endpoints: []string{"billing.getGithubPackagesBillingUser"}},
	{Method: "GET", Path: "/users/{username}/settings/billing/premium_request/usage", Endpoints: []string{"billing.getGithubBillingPremiumRequestUsageReportUser"}},
	{Method: "GET", Path: "/users/{username}/settings/billing/shared-storage", Endpoints: []string{"billing.getSharedStorageBillingUser"}},
	{Method: "GET", Path: "/users/{username}/settings/billing/usage", Endpoints: []string{"billing.getGithubBillingUsageReportUser"}},
	{Method: "GET", Path: "/users/{username}/settings/billing/usage/summary", Endpoints: []string{"billing.getGithubBillingUsageSummaryReportUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /organizations/{org}/settings/billing/budgets":             listBudgets,
	"GET /organizations/{org}/settings/billing/budgets/{budget_id}": getBudget,
	"GET /organizations/{org}/settings/billing/usage":               getOrgUsageReport,
	"GET /organizations/{org}/settings/billing/usage/summary":       getOrgUsageSummary,
	"GET /orgs/{org}/settings/billing/actions":                      getOrgActionsBilling,
	"GET /orgs/{org}/settings/billing/packages":                     getOrgPackagesBilling,
	"GET /orgs/{org}/settings/billing/shared-storage":               getOrgSharedStorageBilling,
	"GET /users/{username}/settings/billing/actions":                getUserActionsBilling,
}

// Register adds the billing API group routes to the router.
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
