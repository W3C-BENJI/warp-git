// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package ratelimit

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should read the live rate-limit
// buckets and map them to the payloads in models.go before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the ratelimit API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetRateLimit(ctx context.Context) (any, error) {
	// TODO: read the core/search/graphql buckets from the rate-limit middleware.
	return nil, ErrNotImplemented
}
