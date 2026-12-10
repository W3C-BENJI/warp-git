// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package gists

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the gist scope, read
// the gist storage and map the rows to the DTOs in models.go before the route
// is enabled.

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

// Service implements the gists API v2 business logic.
type Service struct{}

// NewService returns a gists service.
func NewService() *Service {
	return &Service{}
}

func (s *Service) ListGists(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: list the authenticated user's gists, or public gists when anonymous.
	return nil, ErrNotImplemented
}

func (s *Service) ListPublicGists(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: list public gists ordered by update time.
	return nil, ErrNotImplemented
}

func (s *Service) ListStarredGists(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: list the gists starred by the authenticated user.
	return nil, ErrNotImplemented
}

func (s *Service) GetGist(ctx context.Context, gistID string) (any, error) {
	// TODO: load the gist by ID and respect visibility.
	return nil, ErrNotImplemented
}

func (s *Service) ListGistComments(ctx context.Context, gistID string, opts ListOptions) (any, error) {
	// TODO: page the comments of the gist.
	return nil, ErrNotImplemented
}

func (s *Service) GetGistComment(ctx context.Context, gistID string, commentID int64) (any, error) {
	// TODO: load one comment scoped to the gist.
	return nil, ErrNotImplemented
}

func (s *Service) ListGistCommits(ctx context.Context, gistID string, opts ListOptions) (any, error) {
	// TODO: page the revisions of the gist.
	return nil, ErrNotImplemented
}

func (s *Service) ListGistsForUser(ctx context.Context, username string, opts ListOptions) (any, error) {
	// TODO: resolve the user and list their public gists.
	return nil, ErrNotImplemented
}
