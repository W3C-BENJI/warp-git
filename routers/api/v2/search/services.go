// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package search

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

// Service implements the search API v2 business logic.
type Service struct{}

// NewService returns a search service.
func NewService() *Service {
	return &Service{}
}

func (s *Service) SearchCode(ctx context.Context, keyword string, opts ListOptions) (any, error) {
	// TODO: run the code indexer for the doer's visible repositories.
	return nil, ErrNotImplemented
}

func (s *Service) SearchCommits(ctx context.Context, keyword string, opts ListOptions) (any, error) {
	// TODO: search commit messages through the git repository layer.
	return nil, ErrNotImplemented
}

func (s *Service) SearchIssues(ctx context.Context, keyword string, opts ListOptions) (any, error) {
	// TODO: search issues and pull requests the doer can read.
	return nil, ErrNotImplemented
}

func (s *Service) SearchLabels(ctx context.Context, keyword string, opts ListOptions) (any, error) {
	// TODO: search labels across visible repositories.
	return nil, ErrNotImplemented
}

func (s *Service) SearchRepositories(ctx context.Context, keyword string, opts ListOptions) (any, error) {
	// TODO: call FindRepositoriesByKeyword and map the rows to API payloads.
	return nil, ErrNotImplemented
}

func (s *Service) SearchTopics(ctx context.Context, keyword string, opts ListOptions) (any, error) {
	// TODO: call FindTopicsByKeyword and map the rows to API payloads.
	return nil, ErrNotImplemented
}

func (s *Service) SearchUsers(ctx context.Context, keyword string, opts ListOptions) (any, error) {
	// TODO: search users subject to the instance explore settings.
	return nil, ErrNotImplemented
}
