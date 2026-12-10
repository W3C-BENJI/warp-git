// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package licenses

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should read the license templates
// from modules/options or call the GORM helpers in models.go and map the rows
// to the GitHub-compatible payloads in modules/structs before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the licenses API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListCommonlyUsedLicenses(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: build the template list from repo_module.Licenses.
	return nil, ErrNotImplemented
}

func (s *Service) GetLicense(ctx context.Context, license string) (any, error) {
	// TODO: load the template body via options.License.
	return nil, ErrNotImplemented
}

func (s *Service) GetRepositoryLicense(ctx context.Context, owner, repo string, opts ListOptions) (any, error) {
	// TODO: resolve the repository and call FindRepoLicensesByRepoID.
	return nil, ErrNotImplemented
}
