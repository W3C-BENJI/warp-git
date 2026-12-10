// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package hostedcompute contains the boilerplate v2 endpoints for the hostedcompute API group.
package hostedcompute

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the hostedcompute API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/settings/network-configurations", Endpoints: []string{"hostedcompute.listNetworkConfigurationsForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/settings/network-configurations", Endpoints: []string{"hostedcompute.createNetworkConfigurationForOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/settings/network-configurations/{network_configuration_id}", Endpoints: []string{"hostedcompute.deleteNetworkConfigurationFromOrg"}},
	{Method: "GET", Path: "/orgs/{org}/settings/network-configurations/{network_configuration_id}", Endpoints: []string{"hostedcompute.getNetworkConfigurationForOrg"}},
	{Method: "PATCH", Path: "/orgs/{org}/settings/network-configurations/{network_configuration_id}", Endpoints: []string{"hostedcompute.updateNetworkConfigurationForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/settings/network-settings/{network_settings_id}", Endpoints: []string{"hostedcompute.getNetworkSettingsForOrg"}},
}

// Register adds the hostedcompute API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
