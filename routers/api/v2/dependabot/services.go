// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package dependabot

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the org or repository
// scope and map the dependabot payloads before its route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the dependabot API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListOrgAlerts(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the dependabot alerts across the organization's repositories.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgRepositoryAccess(ctx context.Context, org string) (any, error) {
	// TODO: load the repositories dependabot may access for the organization.
	return nil, ErrNotImplemented
}

func (s *Service) ListOrgSecrets(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the organization's dependabot secrets.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgSecret(ctx context.Context, org, secretName string) (any, error) {
	// TODO: load one organization dependabot secret without its value.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepoAlerts(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: page the repository's dependabot alerts.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepoAlert(ctx context.Context, owner, repo string, alertNumber int64) (any, error) {
	// TODO: load one alert by its repository-scoped number.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepoSecrets(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: page the repository's dependabot secrets.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepoRunnerSettings(ctx context.Context, owner, repo string) (any, error) {
	// TODO: load the repository's dependabot runner settings.
	return nil, ErrNotImplemented
}
