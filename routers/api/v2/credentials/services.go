// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package credentials

import (
	"context"
	"errors"
)

// TODO: this service is a stub. It should hash each credential, find the
// matching tokens with the helpers in models.go, and delete them.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the credentials API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) RevokeCredentials(ctx context.Context, opts RevokeOption) (any, error) {
	// TODO: hash opts.Credentials, call DeleteAccessTokensByHashes and report the revoked tokens.
	return nil, ErrNotImplemented
}
