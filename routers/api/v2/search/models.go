// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package search

import (
	"fmt"
	"strings"

	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the remaining search sources (repo indexer status, user emails) once
// the code and commit endpoints move off the indexer/git backends.

// RepositoryStatus defines the status of a repository.
type RepositoryStatus int

const (
	RepositoryReady RepositoryStatus = iota
	RepositoryBeingMigrated
	RepositoryPendingTransfer
	RepositoryBroken
)

// TrustModelType defines the types of trust model for a repository.
type TrustModelType int

const (
	DefaultTrustModel TrustModelType = iota
	CommitterTrustModel
	CollaboratorTrustModel
	CollaboratorCommitterTrustModel
)

// Repository represents a git repository.
type Repository struct {
	ID                  int64 `gorm:"primaryKey"`
	OwnerID             int64 `gorm:"uniqueIndex:UQE_repository_s,priority:1;index"`
	OwnerName           string
	LowerName           string `gorm:"uniqueIndex:UQE_repository_s,priority:2;index;not null"`
	Name                string `gorm:"index;not null"`
	Description         string `gorm:"type:text"`
	Website             string `gorm:"type:varchar(2048)"`
	OriginalServiceType int    `gorm:"index"`
	OriginalURL         string `gorm:"type:varchar(2048)"`
	DefaultBranch       string
	DefaultWikiBranch   string
	NumWatches          int
	NumStars            int
	NumForks            int
	NumIssues           int
	NumClosedIssues     int
	NumPulls            int
	NumClosedPulls      int
	NumMilestones       int              `gorm:"not null;default:0"`
	NumClosedMilestones int              `gorm:"not null;default:0"`
	NumProjects         int              `gorm:"not null;default:0"`
	NumClosedProjects   int              `gorm:"not null;default:0"`
	NumActionRuns       int              `gorm:"not null;default:0"`
	NumClosedActionRuns int              `gorm:"not null;default:0"`
	IsPrivate           bool             `gorm:"index"`
	IsEmpty             bool             `gorm:"index"`
	IsArchived          bool             `gorm:"index"`
	IsMirror            bool             `gorm:"index"`
	Status              RepositoryStatus `gorm:"not null;default:0"`
	IsFork              bool             `gorm:"index;not null;default:false"`
	ForkID              int64            `gorm:"index"`
	IsTemplate          bool             `gorm:"index;not null;default:false"`
	TemplateID          int64            `gorm:"index"`
	Size                int64            `gorm:"not null;default:0"`
	GitSize             int64            `gorm:"not null;default:0"`
	LFSSize             int64            `gorm:"not null;default:0"`
	IsFsckEnabled       bool             `gorm:"not null;default:true"`
	Topics              []string         `gorm:"serializer:json;type:text"`
	ObjectFormatName    string           `gorm:"type:varchar(6);not null;default:'sha1'"`
	LatestReleaseID     int64            `gorm:"not null;default:0"`
	TrustModel          TrustModelType
	Avatar              string             `gorm:"type:varchar(64)"`
	CreatedUnix         timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix         timeutil.TimeStamp `gorm:"index"`
	ArchivedUnix        timeutil.TimeStamp `gorm:"default:0"`
}

// TableName keeps the existing physical table name.
func (*Repository) TableName() string { return "repository" }

// Issue represents an issue or pull request matched by a search.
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
	ArchivedUnix    timeutil.TimeStamp
}

// TableName keeps the existing physical table name.
func (*Label) TableName() string { return "label" }

// Topic represents a repository topic.
type Topic struct {
	ID          int64  `gorm:"primaryKey"`
	Name        string `gorm:"type:varchar(50);uniqueIndex"`
	RepoCount   int
	CreatedUnix timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix timeutil.TimeStamp `gorm:"index"`
}

// TableName keeps the existing physical table name.
func (*Topic) TableName() string { return "topic" }

// User represents a user or organization matched by a search.
type User struct {
	ID          int64  `gorm:"primaryKey"`
	LowerName   string `gorm:"uniqueIndex;not null"`
	Name        string `gorm:"uniqueIndex;not null"`
	FullName    string
	Email       string `gorm:"not null"`
	LoginType   int
	LoginName   string
	Type        int
	Location    string
	Website     string
	Language    string `gorm:"type:varchar(5)"`
	Description string

	CreatedUnix   timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix   timeutil.TimeStamp `gorm:"index"`
	LastLoginUnix timeutil.TimeStamp `gorm:"index"`

	IsActive      bool `gorm:"index"`
	IsAdmin       bool
	IsRestricted  bool `gorm:"not null;default:false"`
	ProhibitLogin bool `gorm:"not null;default:false"`

	Avatar          string `gorm:"type:varchar(2048);not null"`
	AvatarEmail     string `gorm:"not null"`
	UseCustomAvatar bool

	NumFollowers int
	NumFollowing int `gorm:"not null;default:0"`
	NumStars     int
	NumRepos     int

	Visibility int `gorm:"not null;default:0"`

	KeepActivityPrivate bool `gorm:"not null;default:false"`
}

// TableName keeps the existing physical table name.
func (*User) TableName() string { return "user" }

// FindRepositoriesByKeyword returns one page of public repositories matching keyword.
func FindRepositoriesByKeyword(db *gorm.DB, keyword string, opts ListOptions) ([]*Repository, int64, error) {
	opts = opts.withDefaults()
	pattern := "%" + strings.ToLower(keyword) + "%"
	match := "lower_name LIKE ? OR LOWER(description) LIKE ?"

	var total int64
	if err := db.Model(&Repository{}).Where(match, pattern, pattern).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("FindRepositoriesByKeyword: count: %w", err)
	}

	repositories := make([]*Repository, 0, opts.PerPage)
	if err := db.Where(match, pattern, pattern).
		Order("num_stars DESC, id ASC").
		Limit(opts.PerPage).
		Offset((opts.Page - 1) * opts.PerPage).
		Find(&repositories).Error; err != nil {
		return nil, 0, fmt.Errorf("FindRepositoriesByKeyword: find: %w", err)
	}
	return repositories, total, nil
}

// FindTopicsByKeyword returns one page of topics matching keyword.
func FindTopicsByKeyword(db *gorm.DB, keyword string, opts ListOptions) ([]*Topic, int64, error) {
	opts = opts.withDefaults()
	pattern := "%" + strings.ToLower(keyword) + "%"

	var total int64
	if err := db.Model(&Topic{}).Where("LOWER(name) LIKE ?", pattern).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("FindTopicsByKeyword: count: %w", err)
	}

	topics := make([]*Topic, 0, opts.PerPage)
	if err := db.Where("LOWER(name) LIKE ?", pattern).
		Order("repo_count DESC, id ASC").
		Limit(opts.PerPage).
		Offset((opts.Page - 1) * opts.PerPage).
		Find(&topics).Error; err != nil {
		return nil, 0, fmt.Errorf("FindTopicsByKeyword: find: %w", err)
	}
	return topics, total, nil
}
