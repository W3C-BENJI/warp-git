// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package shared provides helpers used by the v2 API packages.
package shared

import (
	"net/http"

	"gitea.dev/modules/json"
	"gitea.dev/modules/web"
)

// RESTRoute is one REST endpoint supported by the v2 router.
type RESTRoute struct {
	Method    string   `json:"method"`
	Path      string   `json:"path"`
	Endpoints []string `json:"endpoints"`
}

// WriteJSON writes v as a JSON response with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Register adds every route to the router. Each route echoes the request
// location and the endpoint names it serves until it is implemented.
func Register(m *web.Router, routes []RESTRoute) {
	for _, route := range routes {
		m.Methods(route.Method, route.Path, echoHandler(route))
	}
}

func echoHandler(route RESTRoute) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{
			"location":    req.URL.String(),
			"method":      req.Method,
			"route":       route.Path,
			"endpoints":   route.Endpoints,
			"implemented": false,
		})
	}
}
