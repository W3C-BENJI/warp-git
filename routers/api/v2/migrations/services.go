// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package migrations

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve its scope, call the
// GORM helpers in models.go and map the rows to the GitHub-compatible payloads
// in modules/structs before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the migrations API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListOrgMigrations(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: resolve the organization and page its migration tasks.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgMigration(ctx context.Context, org string, migrationID int64) (any, error) {
	// TODO: load the organization migration task by id.
	return nil, ErrNotImplemented
}

func (s *Service) ListOrgMigrationRepositories(ctx context.Context, org string, migrationID int64, opts ListOptions) (any, error) {
	// TODO: page the repositories created by the migration task.
	return nil, ErrNotImplemented
}

func (s *Service) GetImportStatus(ctx context.Context, owner, repo string) (any, error) {
	// TODO: read the import progress from the repository's migration task.
	return nil, ErrNotImplemented
}

func (s *Service) GetCommitAuthors(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: list the imported commit authors and their user mappings.
	return nil, ErrNotImplemented
}

func (s *Service) GetLargeFiles(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: list the large files recorded during the import.
	return nil, ErrNotImplemented
}

func (s *Service) ListUserMigrations(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: FindMigrateTasksByOwnerID for the authenticated user.
	return nil, ErrNotImplemented
}

func (s *Service) GetUserMigration(ctx context.Context, migrationID int64) (any, error) {
	// TODO: load the authenticated user's migration task by id.
	return nil, ErrNotImplemented
}
