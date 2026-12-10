// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codesofconduct

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should read the static code of
// conduct templates and map them to CodeOfConduct before its route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the codesofconduct API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListCodesOfConduct(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: return the known code of conduct templates.
	return nil, ErrNotImplemented
}

func (s *Service) GetCodeOfConduct(ctx context.Context, key string) (any, error) {
	// TODO: look up the template by key and include its body.
	return nil, ErrNotImplemented
}
