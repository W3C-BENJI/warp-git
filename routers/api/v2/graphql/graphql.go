// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package graphql

import (
	"net/http"
	"strings"

	"gitea.dev/modules/json"
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

func catalogHandler(w http.ResponseWriter, req *http.Request) {
	shared.WriteJSON(w, http.StatusOK, map[string]any{
		"location":    req.URL.String(),
		"api":         "graphql",
		"operations":  Operations,
		"implemented": false,
	})
}

func handler(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		Query         string `json:"query"`
		OperationName string `json:"operationName"`
	}
	_ = json.NewDecoder(req.Body).Decode(&payload)

	name, kind := payload.OperationName, "query"
	if name == "" {
		name, kind = parseOperation(payload.Query)
	} else if strings.HasPrefix(strings.TrimSpace(payload.Query), "mutation") {
		kind = "mutation"
	}

	shared.WriteJSON(w, http.StatusOK, map[string]any{
		"location":      req.URL.String(),
		"api":           "graphql",
		"operation":     name,
		"operationKind": kind,
		"implemented":   false,
	})
}

func parseOperation(query string) (name, kind string) {
	fields := strings.Fields(query)
	if len(fields) < 2 {
		return "", "query"
	}
	kind = fields[0]
	if kind != "query" && kind != "mutation" {
		return "", "query"
	}
	name = fields[1]
	if idx := strings.IndexAny(name, "({"); idx >= 0 {
		name = name[:idx]
	}
	return name, kind
}

// Register adds the GraphQL endpoints to the router.
func Register(m *web.Router) {
	m.Get("/graphql", catalogHandler)
	m.Get("/graphql/operations", catalogHandler)
	m.Post("/graphql", handler)
}
