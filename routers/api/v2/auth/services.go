// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"context"
	"errors"
)

// TODO: these services are stubs. The login, logout, refresh, setup-git and
// switch routes still use the shared echo fallback until their request formats
// are defined and implemented.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the auth API v2 business logic.
type Service struct{}

// NewService returns an auth service.
func NewService() *Service {
	return &Service{}
}

// GetStatus reports the identity bound to the presented token.
func (s *Service) GetStatus(ctx context.Context, rawToken string) (any, error) {
	// TODO: validate the token and resolve the authenticated user.
	return nil, ErrNotImplemented
}

// GetToken returns metadata for the currently authenticated token.
func (s *Service) GetToken(ctx context.Context, rawToken string) (any, error) {
	// TODO: hash the token, call GetAccessTokenByTokenHash and map it to structs.CurrentAccessToken.
	return nil, ErrNotImplemented
}
