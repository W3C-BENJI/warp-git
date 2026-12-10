// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package markdown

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

// Service implements the markdown API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) RenderMarkdown(ctx context.Context, opts Option) (any, error) {
	// TODO: render opts.Text with common.RenderMarkup and return the HTML.
	return nil, ErrNotImplemented
}

func (s *Service) RenderMarkdownRaw(ctx context.Context, text string) (any, error) {
	// TODO: render the raw markdown text to HTML.
	return nil, ErrNotImplemented
}
