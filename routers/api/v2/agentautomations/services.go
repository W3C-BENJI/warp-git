// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package agentautomations

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the repository scope,
// persist the automation rows and map them to the DTOs in models.go before the
// route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the agentautomations API v2 business logic.
type Service struct{}

// NewService returns an agentautomations service.
func NewService() *Service {
	return &Service{}
}

func (s *Service) ListAutomations(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page the automations visible to the authenticated user.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepoAutomationTags(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and page its automation tags.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepoAutomationTag(ctx context.Context, owner, repo string, tagID int64) (any, error) {
	// TODO: resolve the repository and load the automation tag.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepoAutomations(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and page its automations.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepoAutomation(ctx context.Context, owner, repo string, automationID int64) (any, error) {
	// TODO: resolve the repository and load the automation.
	return nil, ErrNotImplemented
}

func (s *Service) ListAutomationRevisions(ctx context.Context, owner, repo string, automationID int64, opts ListOptions) (any, error) {
	// TODO: resolve the automation and page its revisions.
	return nil, ErrNotImplemented
}

func (s *Service) GetAutomationRevision(ctx context.Context, owner, repo string, automationID, revisionID int64) (any, error) {
	// TODO: resolve the automation and load the revision.
	return nil, ErrNotImplemented
}

func (s *Service) ListRepoAutomationTasks(ctx context.Context, owner, repo string, automationID int64, opts ListOptions) (any, error) {
	// TODO: resolve the automation and page its tasks.
	return nil, ErrNotImplemented
}
