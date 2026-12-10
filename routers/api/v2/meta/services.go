// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package meta

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should build the response from
// setting and modules/structs before its route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the meta API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetRoot(ctx context.Context) (any, error) {
	// TODO: list the API root links from setting.AppURL.
	return nil, ErrNotImplemented
}

func (s *Service) GetMeta(ctx context.Context) (any, error) {
	// TODO: report SSH keys, webhook and domain configuration.
	return nil, ErrNotImplemented
}

func (s *Service) GetOctocat(ctx context.Context, saying string) (any, error) {
	// TODO: return the mascot saying, defaulting to "Mona".
	return nil, ErrNotImplemented
}

func (s *Service) GetVersions(ctx context.Context) (any, error) {
	// TODO: return the supported REST API versions.
	return nil, ErrNotImplemented
}

func (s *Service) GetZen(ctx context.Context) (any, error) {
	// TODO: return a random zen saying.
	return nil, ErrNotImplemented
}
