// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package copilotspaces contains the boilerplate v2 endpoints for the copilotspaces API group.
package copilotspaces

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the copilotspaces API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/copilot-spaces", Endpoints: []string{"copilotspaces.listForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/copilot-spaces", Endpoints: []string{"copilotspaces.createForOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/copilot-spaces/{space_number}", Endpoints: []string{"copilotspaces.deleteForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/copilot-spaces/{space_number}", Endpoints: []string{"copilotspaces.getForOrg"}},
	{Method: "PUT", Path: "/orgs/{org}/copilot-spaces/{space_number}", Endpoints: []string{"copilotspaces.updateForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/copilot-spaces/{space_number}/collaborators", Endpoints: []string{"copilotspaces.listCollaboratorsForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/copilot-spaces/{space_number}/collaborators", Endpoints: []string{"copilotspaces.addCollaboratorForOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/copilot-spaces/{space_number}/collaborators/{actor_type}/{actor_identifier}", Endpoints: []string{"copilotspaces.removeCollaboratorForOrg"}},
	{Method: "PUT", Path: "/orgs/{org}/copilot-spaces/{space_number}/collaborators/{actor_type}/{actor_identifier}", Endpoints: []string{"copilotspaces.updateCollaboratorForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/copilot-spaces/{space_number}/resources", Endpoints: []string{"copilotspaces.listResourcesForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/copilot-spaces/{space_number}/resources", Endpoints: []string{"copilotspaces.createResourceForOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/copilot-spaces/{space_number}/resources/{space_resource_id}", Endpoints: []string{"copilotspaces.deleteResourceForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/copilot-spaces/{space_number}/resources/{space_resource_id}", Endpoints: []string{"copilotspaces.getResourceForOrg"}},
	{Method: "PUT", Path: "/orgs/{org}/copilot-spaces/{space_number}/resources/{space_resource_id}", Endpoints: []string{"copilotspaces.updateResourceForOrg"}},
	{Method: "GET", Path: "/users/{username}/copilot-spaces", Endpoints: []string{"copilotspaces.listForUser"}},
	{Method: "POST", Path: "/users/{username}/copilot-spaces", Endpoints: []string{"copilotspaces.createForUser"}},
	{Method: "DELETE", Path: "/users/{username}/copilot-spaces/{space_number}", Endpoints: []string{"copilotspaces.deleteForUser"}},
	{Method: "GET", Path: "/users/{username}/copilot-spaces/{space_number}", Endpoints: []string{"copilotspaces.getForUser"}},
	{Method: "PUT", Path: "/users/{username}/copilot-spaces/{space_number}", Endpoints: []string{"copilotspaces.updateForUser"}},
	{Method: "GET", Path: "/users/{username}/copilot-spaces/{space_number}/collaborators", Endpoints: []string{"copilotspaces.listCollaboratorsForUser"}},
	{Method: "POST", Path: "/users/{username}/copilot-spaces/{space_number}/collaborators", Endpoints: []string{"copilotspaces.addCollaboratorForUser"}},
	{Method: "DELETE", Path: "/users/{username}/copilot-spaces/{space_number}/collaborators/{actor_type}/{actor_identifier}", Endpoints: []string{"copilotspaces.removeCollaboratorForUser"}},
	{Method: "PUT", Path: "/users/{username}/copilot-spaces/{space_number}/collaborators/{actor_type}/{actor_identifier}", Endpoints: []string{"copilotspaces.updateCollaboratorForUser"}},
	{Method: "GET", Path: "/users/{username}/copilot-spaces/{space_number}/resources", Endpoints: []string{"copilotspaces.listResourcesForUser"}},
	{Method: "POST", Path: "/users/{username}/copilot-spaces/{space_number}/resources", Endpoints: []string{"copilotspaces.createResourceForUser"}},
	{Method: "DELETE", Path: "/users/{username}/copilot-spaces/{space_number}/resources/{space_resource_id}", Endpoints: []string{"copilotspaces.deleteResourceForUser"}},
	{Method: "GET", Path: "/users/{username}/copilot-spaces/{space_number}/resources/{space_resource_id}", Endpoints: []string{"copilotspaces.getResourceForUser"}},
	{Method: "PUT", Path: "/users/{username}/copilot-spaces/{space_number}/resources/{space_resource_id}", Endpoints: []string{"copilotspaces.updateResourceForUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/copilot-spaces":                                                    listOrgSpaces,
	"GET /orgs/{org}/copilot-spaces/{space_number}":                                     getOrgSpace,
	"GET /orgs/{org}/copilot-spaces/{space_number}/resources":                           listOrgSpaceResources,
	"GET /orgs/{org}/copilot-spaces/{space_number}/resources/{space_resource_id}":       getOrgSpaceResource,
	"GET /users/{username}/copilot-spaces":                                              listUserSpaces,
	"GET /users/{username}/copilot-spaces/{space_number}":                               getUserSpace,
	"GET /users/{username}/copilot-spaces/{space_number}/resources":                     listUserSpaceResources,
	"GET /users/{username}/copilot-spaces/{space_number}/resources/{space_resource_id}": getUserSpaceResource,
}

// Register adds the copilotspaces API group routes to the router.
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
