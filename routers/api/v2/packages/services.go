// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package packages

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the owner, call the
// GORM helpers in models.go, and map the rows to the GitHub-compatible
// payloads before its route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

func (opts ListOptions) withDefaults() ListOptions {
	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.PerPage < 1 {
		opts.PerPage = defaultPageSize
	}
	if opts.PerPage > maxPageSize {
		opts.PerPage = maxPageSize
	}
	return opts
}

// Service implements the packages API v2 business logic.
type Service struct{}

// NewService returns a packages service.
func NewService() *Service {
	return &Service{}
}

func (s *Service) ListOrgPackages(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: resolve the organization and page its packages.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgPackage(ctx context.Context, org, packageType, packageName string) (any, error) {
	// TODO: resolve the owner and call GetPackageByName.
	return nil, ErrNotImplemented
}

func (s *Service) ListOrgPackageVersions(ctx context.Context, org, packageType, packageName string, opts ListOptions) (any, error) {
	// TODO: call FindPackageVersionsByPackageID for the organization's package.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgPackageVersion(ctx context.Context, org, packageType, packageName string, versionID int64) (any, error) {
	// TODO: load the version and verify it belongs to the organization's package.
	return nil, ErrNotImplemented
}

func (s *Service) ListAuthenticatedUserPackages(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page the packages owned by the authenticated user.
	return nil, ErrNotImplemented
}

func (s *Service) ListUserPackages(ctx context.Context, username string, opts ListOptions) (any, error) {
	// TODO: resolve the user and page their packages.
	return nil, ErrNotImplemented
}

func (s *Service) GetUserPackage(ctx context.Context, username, packageType, packageName string) (any, error) {
	// TODO: resolve the user and call GetPackageByName.
	return nil, ErrNotImplemented
}

func (s *Service) ListUserPackageVersions(ctx context.Context, username, packageType, packageName string, opts ListOptions) (any, error) {
	// TODO: call FindPackageVersionsByPackageID for the user's package.
	return nil, ErrNotImplemented
}
