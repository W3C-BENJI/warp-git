// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package agents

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

// Service implements the agents API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListOrgSecrets(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: resolve the org and page its secrets with FindSecrets.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgPublicKey(ctx context.Context, org string) (any, error) {
	// TODO: return the RSA public key used to encrypt org secret values.
	return nil, ErrNotImplemented
}

func (s *Service) ListOrgVariables(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: resolve the org and page its variables with FindVariables.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgVariable(ctx context.Context, org, name string) (any, error) {
	// TODO: load one org variable by name.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepoSecrets(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and page its secrets with FindSecrets.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepoPublicKey(ctx context.Context, owner, repo string) (any, error) {
	// TODO: return the RSA public key used to encrypt repo secret values.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepoVariables(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and page its variables with FindVariables.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepoVariable(ctx context.Context, owner, repo, name string) (any, error) {
	// TODO: load one repository variable by name.
	return nil, ErrNotImplemented
}
