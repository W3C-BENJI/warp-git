// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package agenttasks

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the repository or
// session scope and map the stored records to the GitHub-compatible payloads in
// models.go before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the agenttasks API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListTasksForRepo(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: page the agent tasks stored for the repository.
	return nil, ErrNotImplemented
}

func (s *Service) GetTaskByRepoAndID(ctx context.Context, owner, repo string, taskID int64) (any, error) {
	// TODO: load the agent task scoped to the repository.
	return nil, ErrNotImplemented
}

func (s *Service) ListSessions(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page the agent sessions visible to the caller.
	return nil, ErrNotImplemented
}

func (s *Service) GetSession(ctx context.Context, sessionID string) (any, error) {
	// TODO: load the agent session by id.
	return nil, ErrNotImplemented
}

func (s *Service) GetSessionLogs(ctx context.Context, sessionID string) (any, error) {
	// TODO: load the log lines for the agent session.
	return nil, ErrNotImplemented
}

func (s *Service) GetJob(ctx context.Context, owner, repo, jobID string) (any, error) {
	// TODO: load the SWE job scoped to the repository.
	return nil, ErrNotImplemented
}

func (s *Service) ListTasks(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page the agent tasks visible to the caller.
	return nil, ErrNotImplemented
}

func (s *Service) GetTaskByID(ctx context.Context, taskID int64) (any, error) {
	// TODO: load the agent task by id.
	return nil, ErrNotImplemented
}
