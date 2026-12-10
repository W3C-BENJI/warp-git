// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issues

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

func (opts ListOptions) withDefaults() ListOptions {
	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.PerPage < 1 {
		opts.PerPage = defaultPageSize
	}
	if opts.PerPage > maxPageSize {
		opts.PerPage = maxPageSize
	}
	return opts
}

// Service implements the issues API v2 business logic.
type Service struct{}

// NewService returns an issues service.
func NewService() *Service {
	return &Service{}
}

func (s *Service) ListIssues(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and call FindIssuesByRepo.
	return nil, ErrNotImplemented
}

func (s *Service) GetIssue(ctx context.Context, owner, repo string, number int64) (any, error) {
	// TODO: resolve the repository and call GetIssueByRepoAndNumber.
	return nil, ErrNotImplemented
}

func (s *Service) ListComments(ctx context.Context, owner, repo string, number int64, opts ListOptions) (any, error) {
	// TODO: resolve the issue and call FindCommentsByIssueID.
	return nil, ErrNotImplemented
}

func (s *Service) ListCommentsForRepo(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and call FindCommentsByRepo.
	return nil, ErrNotImplemented
}

func (s *Service) ListLabels(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and call FindLabelsByRepo.
	return nil, ErrNotImplemented
}

func (s *Service) GetLabel(ctx context.Context, owner, repo, name string) (any, error) {
	// TODO: resolve the repository and call GetLabelByRepoAndName.
	return nil, ErrNotImplemented
}

func (s *Service) ListMilestones(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and call FindMilestonesByRepo.
	return nil, ErrNotImplemented
}

func (s *Service) GetMilestone(ctx context.Context, owner, repo string, number int64) (any, error) {
	// TODO: resolve the repository and call GetMilestoneByRepoAndNumber.
	return nil, ErrNotImplemented
}
