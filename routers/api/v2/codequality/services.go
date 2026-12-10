// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codequality

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the repository scope
// and map the stored rows to the payloads in models.go before the route is
// enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the codequality API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListFindings(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and page its finding rows.
	return nil, ErrNotImplemented
}

func (s *Service) GetFinding(ctx context.Context, owner, repo string, findingNumber int64) (any, error) {
	// TODO: resolve the repository and load the finding by number.
	return nil, ErrNotImplemented
}

func (s *Service) GetSetup(ctx context.Context, owner, repo string) (any, error) {
	// TODO: resolve the repository and read its code quality setup.
	return nil, ErrNotImplemented
}
