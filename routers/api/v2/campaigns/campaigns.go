// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package campaigns contains the boilerplate v2 endpoints for the campaigns API group.
package campaigns

import (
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

// Register adds the campaigns API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
