// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package markdown contains the boilerplate v2 endpoints for the markdown API group.
package markdown

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the markdown API group.
var Routes = []shared.RESTRoute{
	{Method: "POST", Path: "/markdown", Endpoints: []string{"markdown.render"}},
	{Method: "POST", Path: "/markdown/raw", Endpoints: []string{"markdown.renderRaw"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"POST /markdown":     renderMarkdown,
	"POST /markdown/raw": renderMarkdownRaw,
}

// Register adds the markdown API group routes to the router.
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
