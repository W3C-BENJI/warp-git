// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package users

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should call the GORM helpers in
// models.go and map the rows to the GitHub-compatible payloads in
// modules/structs before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the users API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetAuthenticatedUser(ctx context.Context) (any, error) {
	// TODO: load the doer from the request context and map it to the API payload.
	return nil, ErrNotImplemented
}

func (s *Service) ListBlockedUsers(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page user_blocking rows for the authenticated user.
	return nil, ErrNotImplemented
}

func (s *Service) ListEmails(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page email_address rows for the authenticated user.
	return nil, ErrNotImplemented
}

func (s *Service) ListGPGKeys(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page gpg_key rows for the authenticated user.
	return nil, ErrNotImplemented
}

func (s *Service) ListPublicKeys(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page public_key rows for the authenticated user.
	return nil, ErrNotImplemented
}

func (s *Service) GetUserByID(ctx context.Context, id int64) (any, error) {
	// TODO: GetUserByID and map the user to the API payload.
	return nil, ErrNotImplemented
}

func (s *Service) ListUsers(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: FindUsers and build the response envelope.
	return nil, ErrNotImplemented
}

func (s *Service) GetUserByUsername(ctx context.Context, username string) (any, error) {
	// TODO: resolve the user by lower_name and map it to the API payload.
	return nil, ErrNotImplemented
}
