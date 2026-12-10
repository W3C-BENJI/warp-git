// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package oidc

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the organization and
// map its OIDC customization to the GitHub-compatible DTOs in models.go before
// the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the oidc API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListCustomPropertyInclusions(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: load the repository custom properties included in the org's OIDC token.
	return nil, ErrNotImplemented
}

func (s *Service) GetCustomSubTemplate(ctx context.Context, org string) (any, error) {
	// TODO: load the org's OIDC subject claim customization template.
	return nil, ErrNotImplemented
}
