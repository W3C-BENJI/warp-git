// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package agentmerge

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

// Service implements the agentmerge API v2 business logic.
type Service struct{}

// NewService returns an agentmerge service.
func NewService() *Service {
	return &Service{}
}

func (s *Service) GetAgentMergeEnrollment(ctx context.Context, owner, repo string, pullNumber int64) (any, error) {
	// TODO: resolve the pull request and load its enrollment.
	return nil, ErrNotImplemented
}
