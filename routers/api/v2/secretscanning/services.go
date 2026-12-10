// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package secretscanning

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the org or repository
// scope, read the alert and custom pattern data, and map it to the GitHub-compatible
// payloads in models.go before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the secretscanning API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListOrgAlerts(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the secret scanning alerts across the organization's repositories.
	return nil, ErrNotImplemented
}

func (s *Service) ListOrgCustomPatterns(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the organization's secret scanning custom patterns.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgDryRun(ctx context.Context, org string, dryRunID int64) (any, error) {
	// TODO: load the bulk dry run status for the organization's custom patterns.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepoAlerts(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: page the repository's secret scanning alerts.
	return nil, ErrNotImplemented
}

func (s *Service) GetAlert(ctx context.Context, owner, repo string, alertNumber int64) (any, error) {
	// TODO: load one alert by its repository-scoped number.
	return nil, ErrNotImplemented
}

func (s *Service) ListAlertLocations(ctx context.Context, owner, repo string, alertNumber int64, opts ListOptions) (any, error) {
	// TODO: page the detected locations of one alert.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepoCustomPatterns(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: page the repository's secret scanning custom patterns.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepoDryRun(ctx context.Context, owner, repo string, dryRunID int64) (any, error) {
	// TODO: load the bulk dry run status for the repository's custom patterns.
	return nil, ErrNotImplemented
}
