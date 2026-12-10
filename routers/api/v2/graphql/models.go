// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package graphql

// GraphQL owns no tables: resolvers read the models of the groups that own the
// data. This file therefore holds the HTTP DTOs rather than GORM models.
// TODO: add GORM query helpers here when the resolvers start reading the database.

// Request is the body of a POST /graphql request.
type Request struct {
	Query         string `json:"query"`
	OperationName string `json:"operationName"`
}

// CatalogResponse describes the operations advertised by the catalog endpoints.
type CatalogResponse struct {
	Location    string      `json:"location"`
	API         string      `json:"api"`
	Operations  []Operation `json:"operations"`
	Implemented bool        `json:"implemented"`
}

// ExecutionResponse echoes the operation requested from POST /graphql.
type ExecutionResponse struct {
	Location      string `json:"location"`
	API           string `json:"api"`
	Operation     string `json:"operation"`
	OperationKind string `json:"operationKind"`
	Implemented   bool   `json:"implemented"`
}
