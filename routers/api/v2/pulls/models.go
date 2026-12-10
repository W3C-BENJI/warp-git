// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: these models are copies of models/issues so the v2 API can evolve its
// own query layer. The legacy models still own the schema, so do not call
// db.RegisterModel here until the package is wired into migrations.
// TODO: port AutoMerge, ReviewState and the remaining pull tables once their
// endpoints are implemented.

// PullRequest represents relation between pull request and repositories.
type PullRequest struct {
	ID              int64 `gorm:"primaryKey"`
	Type            PullRequestType
	Status          PullRequestStatus
	ConflictedFiles []string `gorm:"serializer:json;type:text"`
	CommitsAhead    int
	CommitsBehind   int

	ChangedProtectedFiles []string `gorm:"serializer:json;type:text"`

	IssueID             int64  `gorm:"index"`
	Issue               *Issue `gorm:"foreignKey:IssueID"`
	Index               int64
	HeadRepoID          int64 `gorm:"index"`
	BaseRepoID          int64 `gorm:"index"`
	HeadBranch          string
	BaseBranch          string
	MergeBase           string `gorm:"size:64"`
	AllowMaintainerEdit bool

	HasMerged      bool   `gorm:"index"`
	MergedCommitID string `gorm:"size:64"`
	MergerID       int64  `gorm:"index"`
	MergedUnix     timeutil.TimeStamp
	Flow           PullRequestFlow
}

// TableName returns the legacy physical table name.
func (PullRequest) TableName() string {
	return "pull_request"
}

// PullRequestType defines pull request type.
type PullRequestType int

const (
	PullRequestGitea PullRequestType = iota
	PullRequestGit
)

// PullRequestStatus defines pull request status.
type PullRequestStatus int

const (
	PullRequestStatusConflict PullRequestStatus = iota
	PullRequestStatusChecking
	PullRequestStatusMergeable
	PullRequestStatusManuallyMerged
	PullRequestStatusError
	PullRequestStatusEmpty
	PullRequestStatusAncestor
	PullRequestStatusUnrelated
)

// PullRequestFlow is the flow of a pull request.
type PullRequestFlow int

const (
	PullRequestFlowGithub PullRequestFlow = iota
	PullRequestFlowAGit
)

// Review represents a review of a pull request.
type Review struct {
	ID             int64 `gorm:"primaryKey"`
	Type           ReviewType
	ReviewerID     int64 `gorm:"index"`
	ReviewerTeamID int64 `gorm:"index"`

	OriginalAuthor   string
	OriginalAuthorID int64
	IssueID          int64  `gorm:"index"`
	Content          string `gorm:"type:text"`
	Official         bool
	CommitID         string `gorm:"size:64"`
	Stale            bool
	Dismissed        bool

	CreatedUnix timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the legacy physical table name.
func (Review) TableName() string {
	return "review"
}

// ReviewType is the type of a review.
type ReviewType int

const (
	ReviewTypeUnknown ReviewType = -1
)

const (
	ReviewTypePending ReviewType = iota
	ReviewTypeApprove
	ReviewTypeComment
	ReviewTypeReject
	ReviewTypeRequest
)

// ReviewComment is a code comment attached to a review. The legacy schema keeps
// review comments in the shared comment table.
type ReviewComment struct {
	ID   int64 `gorm:"primaryKey"`
	Type int

	PosterID int64 `gorm:"index"`
	IssueID  int64 `gorm:"index"`
	ReviewID int64 `gorm:"index"`

	Line     int64
	TreePath string `gorm:"size:4000"`
	Content  string `gorm:"type:text"`

	CommitSHA   string `gorm:"size:64"`
	Patch       string `gorm:"-"`
	PatchQuoted string `gorm:"column:patch;type:text"`
	Invalidated bool

	CreatedUnix timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the legacy physical table name.
func (ReviewComment) TableName() string {
	return "comment"
}

// Issue is the issue row every pull request is backed by.
type Issue struct {
	ID       int64 `gorm:"primaryKey"`
	RepoID   int64 `gorm:"index"`
	Index    int64
	PosterID int64 `gorm:"index"`

	OriginalAuthor   string
	OriginalAuthorID int64
	Title            string `gorm:"column:name"`
	Content          string `gorm:"type:text"`

	IsClosed     bool `gorm:"index"`
	IsPull       bool `gorm:"index"`
	IsLocked     bool
	NumComments  int
	Ref          string
	TimeEstimate int64

	CreatedUnix timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix timeutil.TimeStamp `gorm:"index"`
	ClosedUnix  timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the legacy physical table name.
func (Issue) TableName() string {
	return "issue"
}

// GetPullRequestByRepoAndIndex returns a pull request scoped to its base repo.
func GetPullRequestByRepoAndIndex(db *gorm.DB, repoID, index int64) (*PullRequest, error) {
	pr := &PullRequest{}
	err := db.Preload("Issue").
		Where(map[string]any{"base_repo_id": repoID, "index": index}).
		First(pr).Error
	if err != nil {
		return nil, err
	}
	return pr, nil
}

// FindPullRequestsByRepo returns one page of pull requests for a repository.
func FindPullRequestsByRepo(db *gorm.DB, repoID int64, opts ListOptions) ([]*PullRequest, error) {
	page, perPage := normalizeListOptions(opts)
	prs := make([]*PullRequest, 0, perPage)
	err := db.Where("base_repo_id = ?", repoID).
		Order("id DESC").
		Limit(perPage).
		Offset((page - 1) * perPage).
		Find(&prs).Error
	if err != nil {
		return nil, err
	}
	return prs, nil
}

// FindReviewsByPullID returns one page of reviews for a pull request.
func FindReviewsByPullID(db *gorm.DB, pullID int64, opts ListOptions) ([]*Review, error) {
	page, perPage := normalizeListOptions(opts)
	issueIDs := db.Model(&PullRequest{}).Select("issue_id").Where("id = ?", pullID)
	reviews := make([]*Review, 0, perPage)
	err := db.Where("issue_id IN (?)", issueIDs).
		Order("id ASC").
		Limit(perPage).
		Offset((page - 1) * perPage).
		Find(&reviews).Error
	if err != nil {
		return nil, err
	}
	return reviews, nil
}

func normalizeListOptions(opts ListOptions) (page, perPage int) {
	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.PerPage < 1 {
		opts.PerPage = defaultPageSize
	}
	return opts.Page, opts.PerPage
}
