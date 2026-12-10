// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package copilot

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

// Service implements the copilot API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetOrganizationDetails(ctx context.Context, org string) (any, error) {
	// TODO: resolve the organization and build OrganizationDetails.
	return nil, ErrNotImplemented
}

func (s *Service) ListSeats(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the organization Copilot seats.
	return nil, ErrNotImplemented
}

func (s *Service) GetSeatDetailsForUser(ctx context.Context, org, username string) (any, error) {
	// TODO: look up the member seat.
	return nil, ErrNotImplemented
}

func (s *Service) OrganizationMetrics(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: aggregate Copilot usage metrics for the organization.
	return nil, ErrNotImplemented
}

func (s *Service) OrganizationUsage(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: aggregate Copilot usage for the organization.
	return nil, ErrNotImplemented
}

func (s *Service) TeamMetrics(ctx context.Context, org, teamSlug string, opts ListOptions) (any, error) {
	// TODO: aggregate Copilot usage metrics for the team.
	return nil, ErrNotImplemented
}

func (s *Service) GetCloudAgentConfiguration(ctx context.Context, owner, repo string) (any, error) {
	// TODO: resolve the repository and return its cloud agent configuration.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepositoryCodeReviewSettings(ctx context.Context, owner, repo string) (any, error) {
	// TODO: resolve the repository and return its code review settings.
	return nil, ErrNotImplemented
}
