// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package copilotspaces

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should load the owning
// organization or user, query the Copilot space tables and map the rows to the
// DTOs in models.go before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the copilotspaces API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListOrgSpaces(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the Copilot spaces owned by the organization.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgSpace(ctx context.Context, org string, spaceNumber int64) (any, error) {
	// TODO: resolve the organization and load the Copilot space by number.
	return nil, ErrNotImplemented
}

func (s *Service) ListOrgSpaceResources(ctx context.Context, org string, spaceNumber int64, opts ListOptions) (any, error) {
	// TODO: page the resources attached to the organization's Copilot space.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgSpaceResource(ctx context.Context, org string, spaceNumber, resourceID int64) (any, error) {
	// TODO: load one resource of the organization's Copilot space.
	return nil, ErrNotImplemented
}

func (s *Service) ListUserSpaces(ctx context.Context, username string, opts ListOptions) (any, error) {
	// TODO: page the Copilot spaces owned by the user.
	return nil, ErrNotImplemented
}

func (s *Service) GetUserSpace(ctx context.Context, username string, spaceNumber int64) (any, error) {
	// TODO: resolve the user and load the Copilot space by number.
	return nil, ErrNotImplemented
}

func (s *Service) ListUserSpaceResources(ctx context.Context, username string, spaceNumber int64, opts ListOptions) (any, error) {
	// TODO: page the resources attached to the user's Copilot space.
	return nil, ErrNotImplemented
}

func (s *Service) GetUserSpaceResource(ctx context.Context, username string, spaceNumber, resourceID int64) (any, error) {
	// TODO: load one resource of the user's Copilot space.
	return nil, ErrNotImplemented
}
