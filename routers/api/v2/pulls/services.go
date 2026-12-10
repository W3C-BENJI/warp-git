// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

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

// Service implements the pulls API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListPullRequests(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: FindPullRequestsByRepo + response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) GetPullRequest(ctx context.Context, owner, repo string, pullNumber int64) (any, error) {
	// TODO: GetPullRequestByRepoAndIndex + response mapping.
	return nil, ErrNotImplemented
}

func (s *Service) ListReviews(ctx context.Context, owner, repo string, pullNumber int64, opts ListOptions) (any, error) {
	// TODO: FindReviewsByPullID + response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) ListReviewComments(ctx context.Context, owner, repo string, pullNumber int64, opts ListOptions) (any, error) {
	// TODO: query review comments by issue id + response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) ListCommits(ctx context.Context, owner, repo string, pullNumber int64, opts ListOptions) (any, error) {
	// TODO: read the pull commits from git + response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) ListFiles(ctx context.Context, owner, repo string, pullNumber int64, opts ListOptions) (any, error) {
	// TODO: diff base and head to list changed files + response envelope.
	return nil, ErrNotImplemented
}
