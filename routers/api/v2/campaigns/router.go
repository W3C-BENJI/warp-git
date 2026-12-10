// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package campaigns contains the boilerplate v2 endpoints for the campaigns API group.
package campaigns

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the campaigns API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/campaigns", Endpoints: []string{"campaigns.listOrgCampaigns"}},
	{Method: "POST", Path: "/orgs/{org}/campaigns", Endpoints: []string{"campaigns.createCampaign"}},
	{Method: "DELETE", Path: "/orgs/{org}/campaigns/{campaign_number}", Endpoints: []string{"campaigns.deleteCampaign"}},
	{Method: "GET", Path: "/orgs/{org}/campaigns/{campaign_number}", Endpoints: []string{"campaigns.getCampaignSummary"}},
	{Method: "PATCH", Path: "/orgs/{org}/campaigns/{campaign_number}", Endpoints: []string{"campaigns.updateCampaign"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/campaigns":                   listOrgCampaigns,
	"GET /orgs/{org}/campaigns/{campaign_number}": getCampaignSummary,
}

// Register adds the campaigns API group routes to the router.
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
