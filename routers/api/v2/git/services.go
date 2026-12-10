// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package git

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the repository scope
// and delegate to modules/git, or to services/repository/files for blobs and
// trees, before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the git API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetBlob(ctx context.Context, owner, repo, sha string) (any, error) {
	// TODO: resolve the repository and call files.GetBlobBySHA.
	return nil, ErrNotImplemented
}

func (s *Service) GetCommit(ctx context.Context, owner, repo, sha string) (any, error) {
	// TODO: resolve the commit and convert it to the GitHub-compatible payload.
	return nil, ErrNotImplemented
}

func (s *Service) ListMatchingRefs(ctx context.Context, owner, repo, ref string, opts ListOptions) (any, error) {
	// TODO: list the refs matching the prefix and page them.
	return nil, ErrNotImplemented
}

func (s *Service) GetRef(ctx context.Context, owner, repo, ref string) (any, error) {
	// TODO: resolve the ref and return its object.
	return nil, ErrNotImplemented
}

func (s *Service) GetAnnotatedTag(ctx context.Context, owner, repo, sha string) (any, error) {
	// TODO: load the annotated tag object and its target commit.
	return nil, ErrNotImplemented
}

func (s *Service) GetTree(ctx context.Context, owner, repo, sha string, recursive bool, opts ListOptions) (any, error) {
	// TODO: resolve the repository and call files.GetTreeBySHA.
	return nil, ErrNotImplemented
}
