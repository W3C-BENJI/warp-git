// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package gitignore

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

// Service implements the gitignore API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListTemplates(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: return repository.Gitignores, applying opts.
	return nil, ErrNotImplemented
}

func (s *Service) GetTemplate(ctx context.Context, name string) (any, error) {
	// TODO: read the template with options.Gitignore(name).
	return nil, ErrNotImplemented
}
