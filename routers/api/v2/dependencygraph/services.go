// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package dependencygraph

import (
	"context"
	"errors"
)

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the dependencygraph API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) DiffRange(ctx context.Context, owner, repo, basehead string, opts ListOptions) (any, error) {
	// TODO: load the base and head snapshots and diff their resolved packages.
	return nil, ErrNotImplemented
}

func (s *Service) ExportSBOM(ctx context.Context, owner, repo string) (any, error) {
	// TODO: build the SPDX document from the latest snapshot of the default branch.
	return nil, ErrNotImplemented
}

func (s *Service) FetchSBOMReport(ctx context.Context, owner, repo, sbomUUID string) (any, error) {
	// TODO: load the stored SBOM report by uuid and map it to the response DTO.
	return nil, ErrNotImplemented
}

func (s *Service) GenerateSBOMReport(ctx context.Context, owner, repo string) (any, error) {
	// TODO: queue SBOM report generation and return its report handle.
	return nil, ErrNotImplemented
}
