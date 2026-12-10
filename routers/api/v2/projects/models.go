// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package projects

import (
	"fmt"

	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the remaining project tables (Workflow in project_workflow) once
// their endpoints move into this package.

// Type identifies who owns a project.
type Type uint8

const (
	TypeIndividual Type = iota + 1
	TypeRepository
	TypeOrganization
)

// TemplateType selects the columns a new project starts with.
type TemplateType uint8

const (
	TemplateTypeNone TemplateType = iota
	TemplateTypeBasicKanban
	TemplateTypeBugTriage
)

// CardType selects how a project column card is rendered.
type CardType uint8

const (
	CardTypeTextOnly CardType = iota
	CardTypeImagesAndText
)

// Project represents a project board.
type Project struct {
	ID             int64        `gorm:"primaryKey"`
	Title          string       `gorm:"size:255;index;not null"`
	Description    string       `gorm:"type:text"`
	OwnerID        int64        `gorm:"index"`
	RepoID         int64        `gorm:"index"`
	CreatorID      int64        `gorm:"not null"`
	IsClosed       bool         `gorm:"index"`
	TemplateType   TemplateType `gorm:"column:board_type"`
	CardType       CardType
	Type           Type
	CreatedUnix    timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix    timeutil.TimeStamp `gorm:"index"`
	ClosedDateUnix timeutil.TimeStamp
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Project) TableName() string {
	return "project"
}

// Column is a column of a project board.
type Column struct {
	ID          int64              `gorm:"primaryKey"`
	Title       string             `gorm:"size:255"`
	Default     bool               `gorm:"not null;default:false"`
	Sorting     int8               `gorm:"not null;default:0"`
	Color       string             `gorm:"size:7"`
	ProjectID   int64              `gorm:"index;not null"`
	CreatorID   int64              `gorm:"not null"`
	CreatedUnix timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Column) TableName() string {
	return "project_board"
}

// ProjectIssue places an issue on a project column.
type ProjectIssue struct {
	ID              int64 `gorm:"primaryKey"`
	IssueID         int64 `gorm:"index"`
	ProjectID       int64 `gorm:"index"`
	ProjectColumnID int64 `gorm:"column:project_board_id;index"`
	Sorting         int64 `gorm:"not null;default:0"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (ProjectIssue) TableName() string {
	return "project_issue"
}

// GetProjectByID returns the project with the given id.
func GetProjectByID(db *gorm.DB, id int64) (*Project, error) {
	project := &Project{}
	if err := db.First(project, id).Error; err != nil {
		return nil, fmt.Errorf("GetProjectByID: %w", err)
	}
	return project, nil
}

// FindProjectsByOwnerID returns one page of projects owned by ownerID.
func FindProjectsByOwnerID(db *gorm.DB, ownerID int64, projectType Type, offset, limit int) ([]*Project, error) {
	projects := make([]*Project, 0, limit)
	if err := db.Where("owner_id = ? AND type = ?", ownerID, projectType).
		Order("id").
		Offset(offset).
		Limit(limit).
		Find(&projects).Error; err != nil {
		return nil, fmt.Errorf("FindProjectsByOwnerID: %w", err)
	}
	return projects, nil
}
