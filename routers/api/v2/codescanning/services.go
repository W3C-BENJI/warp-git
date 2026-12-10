// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codescanning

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

// Service implements the codescanning API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

// TODO: these services are stubs. Each one should resolve the repository scope,
// load the alert, analysis or CodeQL database, and map it to the DTOs in
// models.go before the route is enabled.

func (s *Service) ListAlertsForOrg(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the code scanning alerts of the organization.
	return nil, ErrNotImplemented
}

func (s *Service) ListAlertsForRepo(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: page the code scanning alerts of the repository.
	return nil, ErrNotImplemented
}

func (s *Service) GetAlert(ctx context.Context, owner, repo string, alertNumber int64) (any, error) {
	// TODO: load the alert by number and map it to Alert.
	return nil, ErrNotImplemented
}

func (s *Service) ListAlertInstances(ctx context.Context, owner, repo string, alertNumber int64, opts ListOptions) (any, error) {
	// TODO: page the instances of an alert.
	return nil, ErrNotImplemented
}

func (s *Service) ListRecentAnalyses(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: page the most recent analyses of the repository.
	return nil, ErrNotImplemented
}

func (s *Service) GetAnalysis(ctx context.Context, owner, repo string, analysisID int64) (any, error) {
	// TODO: load the analysis and map it to Analysis.
	return nil, ErrNotImplemented
}

func (s *Service) ListCodeQLDatabases(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: page the CodeQL databases of the repository.
	return nil, ErrNotImplemented
}

func (s *Service) GetCodeQLDatabase(ctx context.Context, owner, repo, language string) (any, error) {
	// TODO: load the CodeQL database for the language.
	return nil, ErrNotImplemented
}
