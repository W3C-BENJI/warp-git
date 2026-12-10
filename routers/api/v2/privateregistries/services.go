// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package privateregistries

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the organization,
// load the registry configuration and map it to the DTOs in models.go before
// its route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the privateregistries API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListOrgPrivateRegistries(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the organization's registry configurations without their values.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgPrivateRegistry(ctx context.Context, org, secretName string) (any, error) {
	// TODO: load one registry configuration by its secret name.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgPublicKey(ctx context.Context, org string) (any, error) {
	// TODO: return the public key used to encrypt registry secrets.
	return nil, ErrNotImplemented
}

func (s *Service) CreateOrgPrivateRegistry(ctx context.Context, org string, req CreatePrivateRegistryRequest) (any, error) {
	// TODO: validate and persist the encrypted registry configuration.
	return nil, ErrNotImplemented
}

func (s *Service) UpdateOrgPrivateRegistry(ctx context.Context, org, secretName string, req UpdatePrivateRegistryRequest) (any, error) {
	// TODO: validate and persist the updated registry configuration.
	return nil, ErrNotImplemented
}

func (s *Service) DeleteOrgPrivateRegistry(ctx context.Context, org, secretName string) error {
	// TODO: delete the registry configuration and its encrypted value.
	return ErrNotImplemented
}
