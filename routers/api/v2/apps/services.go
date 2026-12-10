// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package apps

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the authenticated app
// or installation scope, call the GORM helpers in models.go, and map the rows
// to the GitHub-compatible payloads in modules/structs before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the apps API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetAuthenticatedApp(ctx context.Context) (any, error) {
	// TODO: resolve the OAuth2 application from the authenticated token.
	return nil, ErrNotImplemented
}

func (s *Service) GetWebhookConfig(ctx context.Context) (any, error) {
	// TODO: load the app-level Webhook row and map its config.
	return nil, ErrNotImplemented
}

func (s *Service) ListWebhookDeliveries(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: FindHookTasksByHookID for the app hook.
	return nil, ErrNotImplemented
}

func (s *Service) GetWebhookDelivery(ctx context.Context, deliveryID int64) (any, error) {
	// TODO: load the HookTask by id and map request/response details.
	return nil, ErrNotImplemented
}

func (s *Service) ListInstallations(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page app installations once an installation table exists.
	return nil, ErrNotImplemented
}

func (s *Service) GetAppBySlug(ctx context.Context, slug string) (any, error) {
	// TODO: GetOAuth2ApplicationByClientID and map it to the app payload.
	return nil, ErrNotImplemented
}

func (s *Service) ListPlans(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: return the marketplace plan catalog.
	return nil, ErrNotImplemented
}

func (s *Service) ListInstallationsForAuthenticatedUser(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page the installations visible to the authenticated user.
	return nil, ErrNotImplemented
}
