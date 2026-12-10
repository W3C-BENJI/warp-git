// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package projects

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

// Service implements the projects API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListProjectsForOrg(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: FindProjectsByOwnerID for the organization and map to the API payload.
	return nil, ErrNotImplemented
}

func (s *Service) ListProjectsForRepo(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and page its projects.
	return nil, ErrNotImplemented
}

func (s *Service) ListProjectsForUser(ctx context.Context, username string, opts ListOptions) (any, error) {
	// TODO: resolve the user and page their projects.
	return nil, ErrNotImplemented
}

func (s *Service) GetProject(ctx context.Context, projectID int64) (any, error) {
	// TODO: GetProjectByID and map the row to the API payload.
	return nil, ErrNotImplemented
}

func (s *Service) ListProjectColumns(ctx context.Context, projectID int64, opts ListOptions) (any, error) {
	// TODO: page project_board rows for the project.
	return nil, ErrNotImplemented
}

func (s *Service) GetProjectColumn(ctx context.Context, columnID int64) (any, error) {
	// TODO: load the project_board row by id.
	return nil, ErrNotImplemented
}

func (s *Service) ListProjectCards(ctx context.Context, columnID int64, opts ListOptions) (any, error) {
	// TODO: page project_issue rows placed in the column.
	return nil, ErrNotImplemented
}

func (s *Service) GetProjectCard(ctx context.Context, cardID int64) (any, error) {
	// TODO: load the project_issue row and its issue.
	return nil, ErrNotImplemented
}
