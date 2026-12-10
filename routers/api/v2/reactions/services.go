// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package reactions

import (
	"context"
	"errors"
)

// TODO: these services are stubs. Each one should resolve the issue, comment
// or release scope, call the GORM helpers in models.go, and map the rows to
// the GitHub-compatible payloads in modules/structs.

// ErrNotImplemented is returned by service methods that are still stubs.
var ErrNotImplemented = errors.New("not implemented")

// ListOptions carries pagination for list endpoints.
type ListOptions struct {
	Page    int
	PerPage int
}

// Service implements the reactions API v2 business logic.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ListTeamDiscussionCommentReactions(_ context.Context, org, teamSlug string, discussionNumber, commentNumber int64, opts ListOptions) (any, error) {
	// TODO: team discussions have no storage yet; return an empty GitHub-compatible list.
	return nil, ErrNotImplemented
}

func (s *Service) ListTeamDiscussionReactions(_ context.Context, org, teamSlug string, discussionNumber int64, opts ListOptions) (any, error) {
	// TODO: team discussions have no storage yet; return an empty GitHub-compatible list.
	return nil, ErrNotImplemented
}

func (s *Service) ListCommitCommentReactions(_ context.Context, owner, repo string, commentID int64, opts ListOptions) (any, error) {
	// TODO: FindReactionsByCommentID and map the rows to api.Reaction.
	return nil, ErrNotImplemented
}

func (s *Service) ListIssueCommentReactions(_ context.Context, owner, repo string, commentID int64, opts ListOptions) (any, error) {
	// TODO: FindReactionsByCommentID and map the rows to api.Reaction.
	return nil, ErrNotImplemented
}

func (s *Service) ListIssueReactions(_ context.Context, owner, repo string, issueNumber int64, opts ListOptions) (any, error) {
	// TODO: resolve the issue by index, then use FindReactionsByIssueID.
	return nil, ErrNotImplemented
}

func (s *Service) ListPullRequestReviewCommentReactions(_ context.Context, owner, repo string, commentID int64, opts ListOptions) (any, error) {
	// TODO: FindReactionsByCommentID and map the rows to api.Reaction.
	return nil, ErrNotImplemented
}

func (s *Service) ListReleaseReactions(_ context.Context, owner, repo string, releaseID int64, opts ListOptions) (any, error) {
	// TODO: page the rows with release_id set and map them to api.Reaction.
	return nil, ErrNotImplemented
}
