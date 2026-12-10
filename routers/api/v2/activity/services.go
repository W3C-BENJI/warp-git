// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package activity

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve its scope, call the
// GORM helpers in models.go and map the rows to the GitHub-compatible payloads
// in modules/structs before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the activity API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListPublicEvents(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: FindPublicActions and convert the rows to API events.
	return nil, ErrNotImplemented
}

func (s *Service) GetFeeds(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page the activity feeds for the requested scope.
	return nil, ErrNotImplemented
}

func (s *Service) ListNotifications(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page the notifications of the authenticated user.
	return nil, ErrNotImplemented
}

func (s *Service) GetThread(ctx context.Context, threadID int64) (any, error) {
	// TODO: load the notification thread and its subject.
	return nil, ErrNotImplemented
}

func (s *Service) ListPublicEventsForRepoNetwork(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: collect the network events for the repository.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepoEvents(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: filter the public actions by repository.
	return nil, ErrNotImplemented
}

func (s *Service) ListStargazers(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: FindStarsByRepo and load each stargazer.
	return nil, ErrNotImplemented
}

func (s *Service) ListReposStarredByUser(ctx context.Context, username string, opts ListOptions) (any, error) {
	// TODO: page the repositories starred by the user.
	return nil, ErrNotImplemented
}
