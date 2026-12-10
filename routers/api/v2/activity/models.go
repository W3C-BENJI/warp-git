// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package activity

import (
	"fmt"

	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the remaining activity models (Watch, ActionList, UserHeatmapData,
// Statistic, ...) once their endpoints move into this package.

// ActionType represents the type of an action.
type ActionType int

const (
	ActionCreateRepo ActionType = iota + 1
	ActionRenameRepo
	ActionStarRepo
	ActionWatchRepo
	ActionCommitRepo
	ActionCreateIssue
	ActionCreatePullRequest
	ActionTransferRepo
	ActionPushTag
	ActionCommentIssue
	ActionMergePullRequest
	ActionCloseIssue
	ActionReopenIssue
	ActionClosePullRequest
	ActionReopenPullRequest
	ActionDeleteTag
	ActionDeleteBranch
	ActionMirrorSyncPush
	ActionMirrorSyncCreate
	ActionMirrorSyncDelete
	ActionApprovePullRequest
	ActionRejectPullRequest
	ActionCommentPull
	ActionPublishRelease
	ActionPullReviewDismissed
	ActionPullRequestReadyForReview
	ActionAutoMergePullRequest
)

// Action represents an entry in the activity feed.
type Action struct {
	ID          int64 `gorm:"primaryKey"`
	UserID      int64 `gorm:"index"`
	OpType      ActionType
	ActUserID   int64 `gorm:"index"`
	RepoID      int64 `gorm:"index"`
	CommentID   int64 `gorm:"index"`
	IsDeleted   bool  `gorm:"not null;default:false"`
	RefName     string
	IsPrivate   bool               `gorm:"not null;default:false"`
	Content     string             `gorm:"type:text"`
	CreatedUnix timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Action) TableName() string {
	return "action"
}

// NotificationStatus is the status of the notification (read or unread).
type NotificationStatus uint8

const (
	NotificationStatusUnread NotificationStatus = iota + 1
	NotificationStatusRead
	NotificationStatusPinned
)

// NotificationSource is the source of the notification (issue, PR, commit, etc).
type NotificationSource uint8

const (
	NotificationSourceIssue NotificationSource = iota + 1
	NotificationSourcePullRequest
	NotificationSourceCommit
	NotificationSourceRepository
)

// Notification represents a notification thread.
type Notification struct {
	ID          int64              `gorm:"primaryKey"`
	UserID      int64              `gorm:"index;not null"`
	RepoID      int64              `gorm:"index;not null"`
	Status      NotificationStatus `gorm:"not null"`
	Source      NotificationSource `gorm:"not null"`
	IssueID     int64              `gorm:"index;not null"`
	CommitID    string             `gorm:"index"`
	CommentID   int64
	UpdatedBy   int64              `gorm:"index;not null"`
	CreatedUnix timeutil.TimeStamp `gorm:"not null"`
	UpdatedUnix timeutil.TimeStamp `gorm:"index;not null"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Notification) TableName() string {
	return "notification"
}

// Star represents a starred repo by a user.
type Star struct {
	ID          int64              `gorm:"primaryKey"`
	UID         int64              `gorm:"uniqueIndex:UQE_star_s,priority:1"`
	RepoID      int64              `gorm:"uniqueIndex:UQE_star_s,priority:2"`
	CreatedUnix timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Star) TableName() string {
	return "star"
}

// FindPublicActions returns one page of public, non-deleted activity entries.
func FindPublicActions(db *gorm.DB, offset, limit int) ([]*Action, error) {
	actions := make([]*Action, 0, limit)
	if err := db.Where("is_private = ? AND is_deleted = ?", false, false).
		Order("created_unix DESC, id DESC").
		Offset(offset).
		Limit(limit).
		Find(&actions).Error; err != nil {
		return nil, fmt.Errorf("FindPublicActions: %w", err)
	}
	return actions, nil
}

// FindStarsByRepo returns one page of stars for repoID.
func FindStarsByRepo(db *gorm.DB, repoID int64, offset, limit int) ([]*Star, error) {
	stars := make([]*Star, 0, limit)
	if err := db.Where("repo_id = ?", repoID).
		Order("created_unix DESC, id DESC").
		Offset(offset).
		Limit(limit).
		Find(&stars).Error; err != nil {
		return nil, fmt.Errorf("FindStarsByRepo: %w", err)
	}
	return stars, nil
}
