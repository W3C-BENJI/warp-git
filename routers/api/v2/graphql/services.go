// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package graphql

import (
	"context"
	"errors"
	"strings"
)

// ErrNotImplemented is returned by resolvers that are not wired yet.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for resolvers that page connection fields.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the GraphQL endpoint behavior.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

// Catalog returns the operations advertised by the catalog endpoints.
func (s *Service) Catalog(ctx context.Context, location string) (*CatalogResponse, error) {
	return &CatalogResponse{
		Location:    location,
		API:         "graphql",
		Operations:  Operations,
		Implemented: false,
	}, nil
}

// Execute echoes the operation named by the request.
func (s *Service) Execute(ctx context.Context, location string, req Request) (*ExecutionResponse, error) {
	name, kind := req.OperationName, "query"
	if name == "" {
		name, kind = parseOperation(req.Query)
	} else if strings.HasPrefix(strings.TrimSpace(req.Query), "mutation") {
		kind = "mutation"
	}

	// TODO: dispatch the parsed operation to a resolver instead of echoing it.
	return &ExecutionResponse{
		Location:      location,
		API:           "graphql",
		Operation:     name,
		OperationKind: kind,
		Implemented:   false,
	}, nil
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
