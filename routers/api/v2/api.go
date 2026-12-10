// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package v2

import (
	"net/http"

	"gitea.dev/modules/json"
	"gitea.dev/modules/web"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func locationHandler(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"method":   req.Method,
		"location": req.URL.String(),
	})
}

func endpointsHandler(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"location":   req.URL.String(),
		"namespaces": Endpoints,
	})
}

// Routes registers all v2 APIs routes to web application.
func Routes() *web.Router {
	m := web.NewRouter()

	m.Get("/", locationHandler)
	m.Get("/endpoints", endpointsHandler)

	m.NotFound(func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"method":   req.Method,
			"location": req.URL.String(),
		})
	})
	return m
}
