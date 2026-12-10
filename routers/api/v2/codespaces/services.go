// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codespaces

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

// Service implements the codespaces API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListInOrganization(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: resolve the organization and page its codespaces.
	return nil, ErrNotImplemented
}

func (s *Service) ListOrgSecrets(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the organization codespace secrets.
	return nil, ErrNotImplemented
}

func (s *Service) GetCodespacesForUserInOrg(ctx context.Context, org, username string, opts ListOptions) (any, error) {
	// TODO: page the user's codespaces scoped to the organization.
	return nil, ErrNotImplemented
}

func (s *Service) ListInRepositoryForAuthenticatedUser(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: page the authenticated user's codespaces for the repository.
	return nil, ErrNotImplemented
}

func (s *Service) ListDevcontainersInRepositoryForAuthenticatedUser(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: list the devcontainer definitions available for the repository.
	return nil, ErrNotImplemented
}

func (s *Service) RepoMachinesForAuthenticatedUser(ctx context.Context, owner, repo string) (any, error) {
	// TODO: list the machine types available for the repository.
	return nil, ErrNotImplemented
}

func (s *Service) ListForAuthenticatedUser(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page the authenticated user's codespaces.
	return nil, ErrNotImplemented
}

func (s *Service) GetForAuthenticatedUser(ctx context.Context, codespaceName string) (any, error) {
	// TODO: load the codespace by name for the authenticated user.
	return nil, ErrNotImplemented
}
