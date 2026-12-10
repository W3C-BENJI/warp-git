// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package billing

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the organization or
// user scope, aggregate the billing data and map it to the DTOs in models.go
// before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the billing API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListBudgets(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: page the organization budgets and build a BudgetList.
	return nil, ErrNotImplemented
}

func (s *Service) GetBudget(ctx context.Context, org string, budgetID int64) (any, error) {
	// TODO: load one budget scoped to the organization.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgUsageReport(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: aggregate the organization usage items into a UsageReport.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgUsageSummary(ctx context.Context, org string) (any, error) {
	// TODO: aggregate the organization usage summary.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgActionsBilling(ctx context.Context, org string) (any, error) {
	// TODO: sum the organization Actions minutes into ActionsBilling.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgPackagesBilling(ctx context.Context, org string) (any, error) {
	// TODO: sum the organization Packages bandwidth into PackagesBilling.
	return nil, ErrNotImplemented
}

func (s *Service) GetOrgSharedStorageBilling(ctx context.Context, org string) (any, error) {
	// TODO: compute the organization shared storage into SharedStorageBilling.
	return nil, ErrNotImplemented
}

func (s *Service) GetUserActionsBilling(ctx context.Context, username string) (any, error) {
	// TODO: sum the user Actions minutes into ActionsBilling.
	return nil, ErrNotImplemented
}
