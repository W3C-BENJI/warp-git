// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hostedcompute

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the organization
// scope, load the configuration from storage, and map it to the payloads in
// models.go before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the hostedcompute API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListNetworkConfigurationsForOrg(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: look up the org and page its network configurations.
	return nil, ErrNotImplemented
}

func (s *Service) CreateNetworkConfigurationForOrg(ctx context.Context, org string, input *CreateNetworkConfigurationRequest) (any, error) {
	// TODO: validate the settings ids and persist the configuration.
	return nil, ErrNotImplemented
}

func (s *Service) GetNetworkConfigurationForOrg(ctx context.Context, org, configID string) (any, error) {
	// TODO: load the configuration scoped to the org.
	return nil, ErrNotImplemented
}

func (s *Service) UpdateNetworkConfigurationForOrg(ctx context.Context, org, configID string, input *UpdateNetworkConfigurationRequest) (any, error) {
	// TODO: load and update the configuration scoped to the org.
	return nil, ErrNotImplemented
}

func (s *Service) DeleteNetworkConfigurationFromOrg(ctx context.Context, org, configID string) (any, error) {
	// TODO: delete the configuration scoped to the org.
	return nil, ErrNotImplemented
}

func (s *Service) GetNetworkSettingsForOrg(ctx context.Context, org, settingsID string) (any, error) {
	// TODO: load the network settings scoped to the org.
	return nil, ErrNotImplemented
}
