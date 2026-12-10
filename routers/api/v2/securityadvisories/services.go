// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package securityadvisories

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the advisory scope,
// load the rows and map them to the DTOs in models.go before the route is
// enabled. The write endpoints still use the shared echo fallback.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the securityadvisories API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListGlobalAdvisories(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page the published global advisories and build the response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) GetGlobalAdvisory(ctx context.Context, ghsaID string) (any, error) {
	// TODO: load the global advisory by GHSA id and map it to Advisory.
	return nil, ErrNotImplemented
}

func (s *Service) ListOrgRepositoryAdvisories(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: resolve the organization and page the advisories of its repositories.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepositoryAdvisories(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and page its advisories.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepositoryAdvisory(ctx context.Context, owner, repo, ghsaID string) (any, error) {
	// TODO: resolve the repository and load the advisory by GHSA id.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepositoryAdvisoryComments(ctx context.Context, owner, repo, ghsaID string, opts ListOptions) (any, error) {
	// TODO: page the comments of the repository advisory.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepositoryAdvisoryComment(ctx context.Context, owner, repo, ghsaID string, commentID int64) (any, error) {
	// TODO: load one advisory comment by id.
	return nil, ErrNotImplemented
}
