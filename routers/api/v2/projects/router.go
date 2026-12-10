// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package projects contains the v2 endpoints for the projects API group.
package projects

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the projects API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/orgs/{org}/projects", Endpoints: []string{"projects.listForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/projects", Endpoints: []string{"projects.createForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/projectsV2", Endpoints: []string{"projects.listForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/projectsV2/{project_number}", Endpoints: []string{"projects.getForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/projectsV2/{project_number}/drafts", Endpoints: []string{"projects.createDraftItemForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/projectsV2/{project_number}/fields", Endpoints: []string{"projects.listFieldsForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/projectsV2/{project_number}/fields", Endpoints: []string{"projects.addFieldForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/projectsV2/{project_number}/fields/{field_id}", Endpoints: []string{"projects.getFieldForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/projectsV2/{project_number}/items", Endpoints: []string{"projects.listItemsForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/projectsV2/{project_number}/items", Endpoints: []string{"projects.addItemForOrg"}},
	{Method: "DELETE", Path: "/orgs/{org}/projectsV2/{project_number}/items/{item_id}", Endpoints: []string{"projects.deleteItemForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/projectsV2/{project_number}/items/{item_id}", Endpoints: []string{"projects.getOrgItem"}},
	{Method: "PATCH", Path: "/orgs/{org}/projectsV2/{project_number}/items/{item_id}", Endpoints: []string{"projects.updateItemForOrg"}},
	{Method: "POST", Path: "/orgs/{org}/projectsV2/{project_number}/views", Endpoints: []string{"projects.createViewForOrg"}},
	{Method: "GET", Path: "/orgs/{org}/projectsV2/{project_number}/views/{view_number}/items", Endpoints: []string{"projects.listViewItemsForOrg"}},
	{Method: "DELETE", Path: "/projects/columns/cards/{card_id}", Endpoints: []string{"projects.deleteCard"}},
	{Method: "GET", Path: "/projects/columns/cards/{card_id}", Endpoints: []string{"projects.getCard"}},
	{Method: "PATCH", Path: "/projects/columns/cards/{card_id}", Endpoints: []string{"projects.updateCard"}},
	{Method: "POST", Path: "/projects/columns/cards/{card_id}/moves", Endpoints: []string{"projects.moveCard"}},
	{Method: "DELETE", Path: "/projects/columns/{column_id}", Endpoints: []string{"projects.deleteColumn"}},
	{Method: "GET", Path: "/projects/columns/{column_id}", Endpoints: []string{"projects.getColumn"}},
	{Method: "PATCH", Path: "/projects/columns/{column_id}", Endpoints: []string{"projects.updateColumn"}},
	{Method: "GET", Path: "/projects/columns/{column_id}/cards", Endpoints: []string{"projects.listCards"}},
	{Method: "POST", Path: "/projects/columns/{column_id}/cards", Endpoints: []string{"projects.createCard"}},
	{Method: "POST", Path: "/projects/columns/{column_id}/moves", Endpoints: []string{"projects.moveColumn"}},
	{Method: "DELETE", Path: "/projects/{project_id}", Endpoints: []string{"projects.delete"}},
	{Method: "GET", Path: "/projects/{project_id}", Endpoints: []string{"projects.get"}},
	{Method: "PATCH", Path: "/projects/{project_id}", Endpoints: []string{"projects.update"}},
	{Method: "GET", Path: "/projects/{project_id}/collaborators", Endpoints: []string{"projects.listCollaborators"}},
	{Method: "DELETE", Path: "/projects/{project_id}/collaborators/{username}", Endpoints: []string{"projects.removeCollaborator"}},
	{Method: "PUT", Path: "/projects/{project_id}/collaborators/{username}", Endpoints: []string{"projects.addCollaborator"}},
	{Method: "GET", Path: "/projects/{project_id}/collaborators/{username}/permission", Endpoints: []string{"projects.getPermissionForUser"}},
	{Method: "GET", Path: "/projects/{project_id}/columns", Endpoints: []string{"projects.listColumns"}},
	{Method: "POST", Path: "/projects/{project_id}/columns", Endpoints: []string{"projects.createColumn"}},
	{Method: "GET", Path: "/repos/{owner}/{repo}/projects", Endpoints: []string{"projects.listForRepo"}},
	{Method: "POST", Path: "/repos/{owner}/{repo}/projects", Endpoints: []string{"projects.createForRepo"}},
	{Method: "POST", Path: "/user/projects", Endpoints: []string{"projects.createForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/{user_id}/projectsV2/{project_number}/drafts", Endpoints: []string{"projects.createDraftItemForAuthenticatedUser"}},
	{Method: "POST", Path: "/users/{user_id}/projectsV2/{project_number}/views", Endpoints: []string{"projects.createViewForUser"}},
	{Method: "GET", Path: "/users/{username}/projects", Endpoints: []string{"projects.listForUser"}},
	{Method: "GET", Path: "/users/{username}/projectsV2", Endpoints: []string{"projects.listForUser"}},
	{Method: "GET", Path: "/users/{username}/projectsV2/{project_number}", Endpoints: []string{"projects.getForUser"}},
	{Method: "GET", Path: "/users/{username}/projectsV2/{project_number}/fields", Endpoints: []string{"projects.listFieldsForUser"}},
	{Method: "POST", Path: "/users/{username}/projectsV2/{project_number}/fields", Endpoints: []string{"projects.addFieldForUser"}},
	{Method: "GET", Path: "/users/{username}/projectsV2/{project_number}/fields/{field_id}", Endpoints: []string{"projects.getFieldForUser"}},
	{Method: "GET", Path: "/users/{username}/projectsV2/{project_number}/items", Endpoints: []string{"projects.listItemsForUser"}},
	{Method: "POST", Path: "/users/{username}/projectsV2/{project_number}/items", Endpoints: []string{"projects.addItemForUser"}},
	{Method: "DELETE", Path: "/users/{username}/projectsV2/{project_number}/items/{item_id}", Endpoints: []string{"projects.deleteItemForUser"}},
	{Method: "GET", Path: "/users/{username}/projectsV2/{project_number}/items/{item_id}", Endpoints: []string{"projects.getUserItem"}},
	{Method: "PATCH", Path: "/users/{username}/projectsV2/{project_number}/items/{item_id}", Endpoints: []string{"projects.updateItemForUser"}},
	{Method: "GET", Path: "/users/{username}/projectsV2/{project_number}/views/{view_number}/items", Endpoints: []string{"projects.listViewItemsForUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /orgs/{org}/projects":                listProjectsForOrg,
	"GET /projects/{project_id}":              getProject,
	"GET /projects/{project_id}/columns":      listProjectColumns,
	"GET /projects/columns/{column_id}":       getProjectColumn,
	"GET /projects/columns/{column_id}/cards": listProjectCards,
	"GET /projects/columns/cards/{card_id}":   getProjectCard,
	"GET /repos/{owner}/{repo}/projects":      listProjectsForRepo,
	"GET /users/{username}/projects":          listProjectsForUser,
}

// Register adds the projects API group routes to the router.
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
