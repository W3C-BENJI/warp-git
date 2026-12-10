// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package campaigns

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

// Service implements the campaigns API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

// TODO: these services are stubs. Each one should resolve the organization
// scope, load the campaign, and map it to the GitHub-compatible payloads in
// models.go before the route is enabled.

func (s *Service) ListOrgCampaigns(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the campaigns of the organization.
	return nil, ErrNotImplemented
}

func (s *Service) GetCampaignSummary(ctx context.Context, org string, number int64) (any, error) {
	// TODO: load the campaign by organization and number.
	return nil, ErrNotImplemented
}
