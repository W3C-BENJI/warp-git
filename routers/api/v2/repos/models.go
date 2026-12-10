// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repos

import (
	"fmt"

	"gitea.dev/models/perm"
	"gitea.dev/models/unit"
	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the remaining repository models (LanguageStat, RepoIndexerStatus,
// Watch, Star, Collaboration, ...) once their endpoints move into this package.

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
	ID                              int64 `gorm:"primaryKey"`
	OwnerID                         int64 `gorm:"uniqueIndex:UQE_repository_s,priority:1;index"`
	OwnerName                       string
	LowerName                       string `gorm:"uniqueIndex:UQE_repository_s,priority:2;index;not null"`
	Name                            string `gorm:"index;not null"`
	Description                     string `gorm:"type:text"`
	Website                         string `gorm:"type:varchar(2048)"`
	OriginalServiceType             int    `gorm:"index"`
	OriginalURL                     string `gorm:"type:varchar(2048)"`
	DefaultBranch                   string
	DefaultWikiBranch               string
	NumWatches                      int
	NumStars                        int
	NumForks                        int
	NumIssues                       int
	NumClosedIssues                 int
	NumPulls                        int
	NumClosedPulls                  int
	NumMilestones                   int              `gorm:"not null;default:0"`
	NumClosedMilestones             int              `gorm:"not null;default:0"`
	NumProjects                     int              `gorm:"not null;default:0"`
	NumClosedProjects               int              `gorm:"not null;default:0"`
	NumActionRuns                   int              `gorm:"not null;default:0"`
	NumClosedActionRuns             int              `gorm:"not null;default:0"`
	IsPrivate                       bool             `gorm:"index"`
	IsEmpty                         bool             `gorm:"index"`
	IsArchived                      bool             `gorm:"index"`
	IsMirror                        bool             `gorm:"index"`
	Status                          RepositoryStatus `gorm:"not null;default:0"`
	IsFork                          bool             `gorm:"index;not null;default:false"`
	ForkID                          int64            `gorm:"index"`
	IsTemplate                      bool             `gorm:"index;not null;default:false"`
	TemplateID                      int64            `gorm:"index"`
	Size                            int64            `gorm:"not null;default:0"`
	GitSize                         int64            `gorm:"not null;default:0"`
	LFSSize                         int64            `gorm:"not null;default:0"`
	IsFsckEnabled                   bool             `gorm:"not null;default:true"`
	CloseIssuesViaCommitInAnyBranch bool             `gorm:"not null;default:false"`
	Topics                          []string         `gorm:"serializer:json;type:text"`
	ObjectFormatName                string           `gorm:"type:varchar(6);not null;default:'sha1'"`
	LatestReleaseID                 int64            `gorm:"not null;default:0"`
	TrustModel                      TrustModelType
	Avatar                          string             `gorm:"type:varchar(64)"`
	CreatedUnix                     timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix                     timeutil.TimeStamp `gorm:"index"`
	ArchivedUnix                    timeutil.TimeStamp `gorm:"default:0"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Repository) TableName() string {
	return "repository"
}

// RepoUnit describes the units enabled for a repository.
type RepoUnit struct {
	ID                  int64              `gorm:"primaryKey"`
	RepoID              int64              `gorm:"index"`
	Type                unit.Type          `gorm:"index"`
	Config              string             `gorm:"type:text"`
	CreatedUnix         timeutil.TimeStamp `gorm:"index"`
	AnonymousAccessMode perm.AccessMode    `gorm:"not null;default:0"`
	EveryoneAccessMode  perm.AccessMode    `gorm:"not null;default:0"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (RepoUnit) TableName() string {
	return "repo_unit"
}

// Release represents a release of a repository.
type Release struct {
	ID               int64  `gorm:"primaryKey"`
	RepoID           int64  `gorm:"index;uniqueIndex:UQE_release_n,priority:1"`
	PublisherID      int64  `gorm:"index"`
	TagName          string `gorm:"index;uniqueIndex:UQE_release_n,priority:2"`
	OriginalAuthor   string
	OriginalAuthorID int64 `gorm:"index"`
	LowerTagName     string
	Target           string
	Title            string
	Sha1             string `gorm:"index;type:varchar(64)"`
	NumCommits       int64
	Note             string             `gorm:"type:text"`
	IsDraft          bool               `gorm:"not null;default:false"`
	IsPrerelease     bool               `gorm:"not null;default:false"`
	IsTag            bool               `gorm:"not null;default:false"`
	CreatedUnix      timeutil.TimeStamp `gorm:"index"`
	PublishedUnix    timeutil.TimeStamp `gorm:"not null;default:0"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Release) TableName() string {
	return "release"
}

// GetRepositoryByID returns the repository with the given id.
func GetRepositoryByID(db *gorm.DB, id int64) (*Repository, error) {
	repository := &Repository{}
	if err := db.First(repository, id).Error; err != nil {
		return nil, fmt.Errorf("GetRepositoryByID: %w", err)
	}
	return repository, nil
}

// FindRepositoriesByOwnerID returns one page of repositories owned by ownerID.
func FindRepositoriesByOwnerID(db *gorm.DB, ownerID int64, offset, limit int) ([]*Repository, error) {
	repositories := make([]*Repository, 0, limit)
	if err := db.Where("owner_id = ?", ownerID).
		Order("id").
		Offset(offset).
		Limit(limit).
		Find(&repositories).Error; err != nil {
		return nil, fmt.Errorf("FindRepositoriesByOwnerID: %w", err)
	}
	return repositories, nil
}

// FindReleasesByRepoID returns one page of releases for repoID.
func FindReleasesByRepoID(db *gorm.DB, repoID int64, offset, limit int) ([]*Release, error) {
	releases := make([]*Release, 0, limit)
	if err := db.Where("repo_id = ? AND is_tag = ? AND is_draft = ?", repoID, false, false).
		Order("created_unix DESC, id DESC").
		Offset(offset).
		Limit(limit).
		Find(&releases).Error; err != nil {
		return nil, fmt.Errorf("FindReleasesByRepoID: %w", err)
	}
	return releases, nil
}
