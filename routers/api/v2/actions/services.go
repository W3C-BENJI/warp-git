// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"context"
	"errors"
)

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// TODO: these services are stubs. Each one should resolve the repository scope,
// call the GORM helpers in models.go, and map the rows to the GitHub-compatible
// payloads from modules/structs before the route is enabled.

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the actions API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListWorkflowRuns(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: FindRunsByRepo + response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) GetWorkflowRun(ctx context.Context, owner, repo string, runID int64) (any, error) {
	// TODO: GetRunByRepoAndID + response mapping.
	return nil, ErrNotImplemented
}

func (s *Service) ListJobsForWorkflowRun(ctx context.Context, owner, repo string, runID int64, opts ListOptions) (any, error) {
	// TODO: FindRunJobsByRunID + response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) GetJob(ctx context.Context, owner, repo string, jobID int64) (any, error) {
	// TODO: GetRunJobByRepoAndID + response mapping.
	return nil, ErrNotImplemented
}

func (s *Service) ListArtifacts(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: FindArtifactsByRepo + response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) GetArtifact(ctx context.Context, owner, repo string, artifactID int64) (any, error) {
	// TODO: GetArtifactByRepoAndID + response mapping.
	return nil, ErrNotImplemented
}

func (s *Service) ListWorkflows(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: list workflow files from the repository's default branch.
	return nil, ErrNotImplemented
}

func (s *Service) ListRunners(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: FindRunnersByRepo + response envelope.
	return nil, ErrNotImplemented
}
