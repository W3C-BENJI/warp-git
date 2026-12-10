// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package teams

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the organization and
// team, call the GORM helpers in models.go, and map rows to the payloads in
// modules/structs before the route is enabled.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the teams API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListTeams(ctx context.Context, org string, opts ListOptions) (any, error) {
	// TODO: FindTeamsByOrgID for the organization and map to []*api.Team.
	return nil, ErrNotImplemented
}

func (s *Service) GetTeam(ctx context.Context, org, teamSlug string) (any, error) {
	// TODO: resolve org and lower_name, then map to api.Team.
	return nil, ErrNotImplemented
}

func (s *Service) ListTeamMembers(ctx context.Context, org, teamSlug string, opts ListOptions) (any, error) {
	// TODO: join team_user with user and page the members.
	return nil, ErrNotImplemented
}

func (s *Service) ListTeamRepos(ctx context.Context, org, teamSlug string, opts ListOptions) (any, error) {
	// TODO: join team_repo with repository and page the repos.
	return nil, ErrNotImplemented
}

func (s *Service) ListTeamInvitations(ctx context.Context, org, teamSlug string, opts ListOptions) (any, error) {
	// TODO: page team_invite rows for the team.
	return nil, ErrNotImplemented
}

func (s *Service) GetTeamByID(ctx context.Context, teamID int64) (any, error) {
	// TODO: GetTeamByID and check the doer's read permission.
	return nil, ErrNotImplemented
}

func (s *Service) ListTeamMembersByID(ctx context.Context, teamID int64, opts ListOptions) (any, error) {
	// TODO: page the members of the team addressed by id.
	return nil, ErrNotImplemented
}

func (s *Service) ListUserTeams(ctx context.Context, opts ListOptions) (any, error) {
	// TODO: page the teams the authenticated user belongs to.
	return nil, ErrNotImplemented
}
