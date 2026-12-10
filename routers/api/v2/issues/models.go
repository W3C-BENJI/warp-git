// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issues

import (
	"errors"
	"fmt"

	"gitea.dev/modules/timeutil"
	"gitea.dev/modules/util"

	"gorm.io/gorm"
)

// TODO: port the remaining issue models (IssueLabel, IssueUser, IssuePin,
// IssueDependency, TrackedTime, Reaction, ...) when the routes that need them
// are wired.

// Issue represents an issue or pull request of a repository.
type Issue struct {
	ID               int64 `gorm:"primaryKey"`
	RepoID           int64 `gorm:"index:repo_closed_pull;uniqueIndex:repo_index"`
	Index            int64 `gorm:"column:index;uniqueIndex:repo_index"`
	PosterID         int64 `gorm:"index"`
	OriginalAuthor   string
	OriginalAuthorID int64  `gorm:"index"`
	Title            string `gorm:"column:name"`
	Content          string `gorm:"type:text"`
	ContentVersion   int    `gorm:"not null;default:0"`
	MilestoneID      int64  `gorm:"index"`
	Priority         int
	IsClosed         bool `gorm:"index:repo_closed_pull"`
	IsPull           bool `gorm:"index:repo_closed_pull"`
	NumComments      int
	Ref              string
	DeadlineUnix     timeutil.TimeStamp `gorm:"index"`
	CreatedUnix      timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix      timeutil.TimeStamp `gorm:"index"`
	ClosedUnix       timeutil.TimeStamp `gorm:"index"`
	IsLocked         bool               `gorm:"not null;default:false"`
	TimeEstimate     int64              `gorm:"not null;default:0"`
}

// TableName keeps the existing physical table name.
func (*Issue) TableName() string { return "issue" }

// Comment represents a comment on an issue or pull request.
type Comment struct {
	ID               int64 `gorm:"primaryKey"`
	Type             int
	PosterID         int64 `gorm:"index"`
	OriginalAuthor   string
	OriginalAuthorID int64
	IssueID          int64 `gorm:"index"`
	LabelID          int64
	OldProjectID     int64
	ProjectID        int64
	OldMilestoneID   int64
	MilestoneID      int64
	TimeID           int64
	AssigneeID       int64
	RemovedAssignee  bool
	AssigneeTeamID   int64 `gorm:"not null;default:0"`
	ResolveDoerID    int64
	OldTitle         string
	NewTitle         string
	OldRef           string
	NewRef           string
	DependentIssueID int64 `gorm:"index"`
	Line             int64
	TreePath         string             `gorm:"type:varchar(4000)"`
	Content          string             `gorm:"type:text"`
	ContentVersion   int                `gorm:"not null;default:0"`
	Patch            string             `gorm:"column:patch;type:text"`
	CreatedUnix      timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix      timeutil.TimeStamp `gorm:"index"`
	CommitSHA        string             `gorm:"type:varchar(64)"`
	ReviewID         int64              `gorm:"index"`
	Invalidated      bool
	RefRepoID        int64 `gorm:"index"`
	RefIssueID       int64 `gorm:"index"`
	RefCommentID     int64 `gorm:"index"`
	RefAction        int64 `gorm:"type:smallint"`
	RefIsPull        bool
}

// TableName keeps the existing physical table name.
func (*Comment) TableName() string { return "comment" }

// Label represents a label of a repository or organization.
type Label struct {
	ID              int64 `gorm:"primaryKey"`
	RepoID          int64 `gorm:"index"`
	OrgID           int64 `gorm:"index"`
	Name            string
	Exclusive       bool
	ExclusiveOrder  int `gorm:"not null;default:0"`
	Description     string
	Color           string `gorm:"type:varchar(7)"`
	NumIssues       int
	NumClosedIssues int
	CreatedUnix     timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix     timeutil.TimeStamp `gorm:"index"`
}

// TableName keeps the existing physical table name.
func (*Label) TableName() string { return "label" }

// Milestone represents a milestone of a repository.
type Milestone struct {
	ID              int64 `gorm:"primaryKey"`
	RepoID          int64 `gorm:"index"`
	Name            string
	Content         string `gorm:"type:text"`
	IsClosed        bool
	NumIssues       int
	NumClosedIssues int
	Completeness    int
	CreatedUnix     timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix     timeutil.TimeStamp `gorm:"index"`
	DeadlineUnix    timeutil.TimeStamp
	ClosedDateUnix  timeutil.TimeStamp
}

// TableName keeps the existing physical table name.
func (*Milestone) TableName() string { return "milestone" }

// GetIssueByRepoAndNumber returns the issue with the given index in a repository.
func GetIssueByRepoAndNumber(db *gorm.DB, repoID, number int64) (*Issue, error) {
	if number < 1 {
		return nil, fmt.Errorf("GetIssueByRepoAndNumber: number %d: %w", number, util.ErrNotExist)
	}
	issue := &Issue{}
	if err := db.Where(&Issue{RepoID: repoID, Index: number}).Take(issue).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GetIssueByRepoAndNumber: repo %d number %d: %w", repoID, number, util.ErrNotExist)
		}
		return nil, fmt.Errorf("GetIssueByRepoAndNumber: %w", err)
	}
	return issue, nil
}

// FindIssuesByRepo returns one page of issues for a repository and the total count.
func FindIssuesByRepo(db *gorm.DB, repoID int64, opts ListOptions) ([]*Issue, int64, error) {
	opts = opts.withDefaults()

	var total int64
	if err := db.Model(&Issue{}).Where("repo_id = ?", repoID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("FindIssuesByRepo: count: %w", err)
	}

	issues := make([]*Issue, 0, opts.PerPage)
	if err := db.Where("repo_id = ?", repoID).
		Order("created_unix DESC, id DESC").
		Limit(opts.PerPage).
		Offset((opts.Page - 1) * opts.PerPage).
		Find(&issues).Error; err != nil {
		return nil, 0, fmt.Errorf("FindIssuesByRepo: find: %w", err)
	}
	return issues, total, nil
}

// FindCommentsByIssueID returns one page of comments for an issue and the total count.
func FindCommentsByIssueID(db *gorm.DB, issueID int64, opts ListOptions) ([]*Comment, int64, error) {
	opts = opts.withDefaults()

	var total int64
	if err := db.Model(&Comment{}).Where("issue_id = ?", issueID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("FindCommentsByIssueID: count: %w", err)
	}

	comments := make([]*Comment, 0, opts.PerPage)
	if err := db.Where("issue_id = ?", issueID).
		Order("created_unix ASC, id ASC").
		Limit(opts.PerPage).
		Offset((opts.Page - 1) * opts.PerPage).
		Find(&comments).Error; err != nil {
		return nil, 0, fmt.Errorf("FindCommentsByIssueID: find: %w", err)
	}
	return comments, total, nil
}

// FindCommentsByRepo returns one page of comments across the issues of a repository.
func FindCommentsByRepo(db *gorm.DB, repoID int64, opts ListOptions) ([]*Comment, int64, error) {
	opts = opts.withDefaults()
	issueIDs := db.Model(&Issue{}).Select("id").Where("repo_id = ?", repoID)

	var total int64
	if err := db.Model(&Comment{}).Where("issue_id IN (?)", issueIDs).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("FindCommentsByRepo: count: %w", err)
	}

	comments := make([]*Comment, 0, opts.PerPage)
	if err := db.Where("issue_id IN (?)", issueIDs).
		Order("created_unix DESC, id DESC").
		Limit(opts.PerPage).
		Offset((opts.Page - 1) * opts.PerPage).
		Find(&comments).Error; err != nil {
		return nil, 0, fmt.Errorf("FindCommentsByRepo: find: %w", err)
	}
	return comments, total, nil
}

// GetLabelByRepoAndName returns the label with the given name in a repository.
func GetLabelByRepoAndName(db *gorm.DB, repoID int64, name string) (*Label, error) {
	label := &Label{}
	if err := db.Where(&Label{RepoID: repoID, Name: name}).Take(label).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GetLabelByRepoAndName: repo %d name %q: %w", repoID, name, util.ErrNotExist)
		}
		return nil, fmt.Errorf("GetLabelByRepoAndName: %w", err)
	}
	return label, nil
}

// FindLabelsByRepo returns one page of labels for a repository and the total count.
func FindLabelsByRepo(db *gorm.DB, repoID int64, opts ListOptions) ([]*Label, int64, error) {
	opts = opts.withDefaults()

	var total int64
	if err := db.Model(&Label{}).Where("repo_id = ?", repoID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("FindLabelsByRepo: count: %w", err)
	}

	labels := make([]*Label, 0, opts.PerPage)
	if err := db.Where("repo_id = ?", repoID).
		Order("name ASC, id ASC").
		Limit(opts.PerPage).
		Offset((opts.Page - 1) * opts.PerPage).
		Find(&labels).Error; err != nil {
		return nil, 0, fmt.Errorf("FindLabelsByRepo: find: %w", err)
	}
	return labels, total, nil
}

// GetMilestoneByRepoAndNumber returns the milestone with the given ID in a repository.
func GetMilestoneByRepoAndNumber(db *gorm.DB, repoID, number int64) (*Milestone, error) {
	if number < 1 {
		return nil, fmt.Errorf("GetMilestoneByRepoAndNumber: number %d: %w", number, util.ErrNotExist)
	}
	milestone := &Milestone{}
	if err := db.Where(&Milestone{ID: number, RepoID: repoID}).Take(milestone).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GetMilestoneByRepoAndNumber: repo %d number %d: %w", repoID, number, util.ErrNotExist)
		}
		return nil, fmt.Errorf("GetMilestoneByRepoAndNumber: %w", err)
	}
	return milestone, nil
}

// FindMilestonesByRepo returns one page of milestones for a repository and the total count.
func FindMilestonesByRepo(db *gorm.DB, repoID int64, opts ListOptions) ([]*Milestone, int64, error) {
	opts = opts.withDefaults()

	var total int64
	if err := db.Model(&Milestone{}).Where("repo_id = ?", repoID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("FindMilestonesByRepo: count: %w", err)
	}

	milestones := make([]*Milestone, 0, opts.PerPage)
	if err := db.Where("repo_id = ?", repoID).
		Order("created_unix DESC, id DESC").
		Limit(opts.PerPage).
		Offset((opts.Page - 1) * opts.PerPage).
		Find(&milestones).Error; err != nil {
		return nil, 0, fmt.Errorf("FindMilestonesByRepo: find: %w", err)
	}
	return milestones, total, nil
}
