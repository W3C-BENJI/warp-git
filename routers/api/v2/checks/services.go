// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package checks

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the repository scope,
// call the helpers in models.go, and map the rows to the DTOs before the route
// is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the checks API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetCheckRun(ctx context.Context, owner, repo string, checkRunID int64) (any, error) {
	// TODO: GetActionRunJobByRepoAndID + CheckRun mapping.
	return nil, ErrNotImplemented
}

func (s *Service) ListCheckRunAnnotations(ctx context.Context, owner, repo string, checkRunID int64, opts ListOptions) (any, error) {
	// TODO: annotations have no storage yet; derive them from the action task.
	return nil, ErrNotImplemented
}

func (s *Service) GetCheckSuite(ctx context.Context, owner, repo string, checkSuiteID int64) (any, error) {
	// TODO: load the ActionRun and map it to a CheckSuite.
	return nil, ErrNotImplemented
}

func (s *Service) ListCheckRunsForSuite(ctx context.Context, owner, repo string, checkSuiteID int64, opts ListOptions) (any, error) {
	// TODO: page the ActionRunJob rows of the suite.
	return nil, ErrNotImplemented
}

func (s *Service) ListCheckRunsForRef(ctx context.Context, owner, repo, ref string, opts ListOptions) (any, error) {
	// TODO: resolve ref to a commit and call FindActionRunJobsByRepoAndCommit.
	return nil, ErrNotImplemented
}

func (s *Service) ListCheckSuitesForRef(ctx context.Context, owner, repo, ref string, opts ListOptions) (any, error) {
	// TODO: resolve ref to a commit and page the matching ActionRun rows.
	return nil, ErrNotImplemented
}
