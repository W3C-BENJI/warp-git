// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package interactions

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the org, repository or
// user scope and read the stored interaction settings before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the interactions API v2 business logic.
type Service struct{}

// NewService returns an interactions service.
func NewService() *Service {
	return &Service{}
}

func (s *Service) GetRestrictionsForOrg(ctx context.Context, org string) (any, error) {
	// TODO: resolve the organization and load its interaction limit.
	return nil, ErrNotImplemented
}

func (s *Service) GetPullRequestCreationCapForOrg(ctx context.Context, org string) (any, error) {
	// TODO: resolve the organization and load its pull request creation cap.
	return nil, ErrNotImplemented
}

func (s *Service) GetRestrictionsForRepo(ctx context.Context, owner, repo string) (any, error) {
	// TODO: resolve the repository and load its interaction limit.
	return nil, ErrNotImplemented
}

func (s *Service) GetPullRequestBypassListForRepo(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and page the users, teams and apps that bypass the cap.
	return nil, ErrNotImplemented
}

func (s *Service) GetPullRequestCreationCapForRepo(ctx context.Context, owner, repo string) (any, error) {
	// TODO: resolve the repository and load its pull request creation cap.
	return nil, ErrNotImplemented
}

func (s *Service) GetRestrictionsForAuthenticatedUser(ctx context.Context) (any, error) {
	// TODO: resolve the doer and load the interaction limit shared by their public repos.
	return nil, ErrNotImplemented
}
