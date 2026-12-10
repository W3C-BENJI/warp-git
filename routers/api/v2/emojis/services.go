// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package emojis

import (
	"context"
	"errors"
)

// TODO: these services are stubs. The handlers should read the enabled aliases
// from modules/emoji once the endpoint leaves the shared echo fallback.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the emojis API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListEmojis(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page the aliases from modules/emoji and map them to EmojiList.
	return nil, ErrNotImplemented
}
