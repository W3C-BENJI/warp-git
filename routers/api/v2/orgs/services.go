// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package orgs

import (
	"context"
	"errors"
)

const (
	defaultPageSize = 30
	maxPageSize     = 100
)

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the orgs API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListOrganizations(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: FindOrganizationsPage + response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrganization(ctx context.Context, org string) (any, error) {
	// TODO: GetOrganizationByName + response mapping.
	return nil, ErrNotImplemented
}

func (s *Service) ListMembers(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: FindMembersByOrgID + user lookup + response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) CheckMembershipForUser(ctx context.Context, org, username string) (any, error) {
	// TODO: org_user existence check + 204/404 response.
	return nil, ErrNotImplemented
}

func (s *Service) ListPublicMembers(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: FindMembersByOrgID(publicOnly) + user lookup + response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) CheckPublicMembershipForUser(ctx context.Context, org, username string) (any, error) {
	// TODO: public org_user existence check + 204/404 response.
	return nil, ErrNotImplemented
}

func (s *Service) ListOrganizationsForUser(ctx context.Context, username string, opts ListOptions) (any, error) {
	// TODO: lookup user + org_user join + visible orgs envelope.
	return nil, ErrNotImplemented
}

func (s *Service) ListMyOrganizations(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: resolve doer + org_user join + response envelope.
	return nil, ErrNotImplemented
}
