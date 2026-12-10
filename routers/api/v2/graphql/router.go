// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package graphql

import (
	"gitea.dev/modules/web"
)

// Register adds the GraphQL endpoints to the router.
func Register(m *web.Router) {
	m.Methods("GET", "/graphql", getCatalog)
	m.Methods("GET", "/graphql/operations", getCatalog)
	m.Methods("POST", "/graphql", postGraphQL)
}
