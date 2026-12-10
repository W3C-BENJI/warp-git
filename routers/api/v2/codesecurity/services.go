// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codesecurity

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

// Service implements the codesecurity API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListConfigurationsForOrg(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the configurations of the organization.
	return nil, ErrNotImplemented
}

func (s *Service) GetDefaultConfigurations(ctx context.Context, org string) (any, error) {
	// TODO: load the organization's default configurations.
	return nil, ErrNotImplemented
}

func (s *Service) GetConfiguration(ctx context.Context, org string, configurationID int64) (any, error) {
	// TODO: load the configuration by ID and map it to Configuration.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepositoriesForConfiguration(ctx context.Context, org string, configurationID int64, opts ListOptions) (any, error) {
	// TODO: page the repositories attached to the configuration.
	return nil, ErrNotImplemented
}

func (s *Service) GetConfigurationForRepository(ctx context.Context, owner, repo string) (any, error) {
	// TODO: resolve the repository and its attached configuration.
	return nil, ErrNotImplemented
}
