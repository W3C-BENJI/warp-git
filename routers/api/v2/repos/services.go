// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repos

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the repository scope,
// call the GORM helpers in models.go, and map the rows to the GitHub-compatible
// payloads in modules/structs before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the repos API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListOrgRepositories(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: FindRepositoriesByOwnerID for the organization.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepository(ctx context.Context, owner, repo string) (any, error) {
	// TODO: resolve the owner and map the repository to the API payload.
	return nil, ErrNotImplemented
}

func (s *Service) ListBranches(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: page the branches of the git repository.
	return nil, ErrNotImplemented
}

func (s *Service) GetBranch(ctx context.Context, owner, repo, branch string) (any, error) {
	// TODO: load the branch from the git repository.
	return nil, ErrNotImplemented
}

func (s *Service) ListTags(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: page the tags of the git repository.
	return nil, ErrNotImplemented
}

func (s *Service) ListReleases(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: FindReleasesByRepoID and build the response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) GetRelease(ctx context.Context, owner, repo string, releaseID int64) (any, error) {
	// TODO: GetReleaseByID + response mapping.
	return nil, ErrNotImplemented
}

func (s *Service) ListUserRepositories(ctx context.Context, username string, opts ListOptions) (any, error) {
	// TODO: resolve the user and page their repositories.
	return nil, ErrNotImplemented
}
