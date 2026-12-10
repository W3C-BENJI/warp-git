// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package teams

import (
	"fmt"

	"gitea.dev/models/perm"
	"gitea.dev/models/unit"
	"gitea.dev/modules/structs"
	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the remaining team-related models (Project and its permission
// rows) once the project endpoints are wired. Team discussions have no Gitea
// table; those GitHub-compatible routes stay unimplemented.

// Team represents an organization team.
type Team struct {
	ID                      int64           `gorm:"primaryKey"`
	OrgID                   int64           `gorm:"uniqueIndex:UQE_team_s,priority:1;index"`
	LowerName               string          `gorm:"uniqueIndex:UQE_team_s,priority:2;not null"`
	Name                    string          `gorm:"not null"`
	Description             string          `gorm:"type:text"`
	AccessMode              perm.AccessMode `gorm:"column:authorize;not null;default:0"`
	NumRepos                int
	NumMembers              int
	IncludesAllRepositories bool                `gorm:"not null;default:false"`
	CanCreateOrgRepo        bool                `gorm:"not null;default:false"`
	Visibility              structs.VisibleType `gorm:"not null;default:2"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Team) TableName() string {
	return "team"
}

// TeamUser represents a team-user relation.
type TeamUser struct {
	ID     int64 `gorm:"primaryKey"`
	OrgID  int64 `gorm:"index"`
	TeamID int64 `gorm:"uniqueIndex:UQE_team_user_s,priority:1"`
	UID    int64 `gorm:"uniqueIndex:UQE_team_user_s,priority:2;index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (TeamUser) TableName() string {
	return "team_user"
}

// TeamRepo represents an org-team-repository relation.
type TeamRepo struct {
	ID     int64 `gorm:"primaryKey"`
	OrgID  int64 `gorm:"index"`
	TeamID int64 `gorm:"uniqueIndex:UQE_team_repo_s,priority:1"`
	RepoID int64 `gorm:"uniqueIndex:UQE_team_repo_s,priority:2;index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (TeamRepo) TableName() string {
	return "team_repo"
}

// TeamUnit describes the units enabled for a team.
type TeamUnit struct {
	ID         int64     `gorm:"primaryKey"`
	OrgID      int64     `gorm:"index"`
	TeamID     int64     `gorm:"uniqueIndex:UQE_team_unit_s,priority:1"`
	Type       unit.Type `gorm:"uniqueIndex:UQE_team_unit_s,priority:2"`
	AccessMode perm.AccessMode
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (TeamUnit) TableName() string {
	return "team_unit"
}

// TeamInvite represents an invitation to join a team.
type TeamInvite struct {
	ID          int64              `gorm:"primaryKey"`
	Token       string             `gorm:"uniqueIndex:token;index;not null;default:''"`
	InviterID   int64              `gorm:"not null;default:0"`
	OrgID       int64              `gorm:"index;not null;default:0"`
	TeamID      int64              `gorm:"uniqueIndex:UQE_team_invite_s,priority:1;index;not null;default:0"`
	Email       string             `gorm:"uniqueIndex:UQE_team_invite_s,priority:2;not null;default:''"`
	CreatedUnix timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (TeamInvite) TableName() string {
	return "team_invite"
}

// GetTeamByID returns the team with the given id.
func GetTeamByID(db *gorm.DB, id int64) (*Team, error) {
	team := &Team{}
	if err := db.First(team, id).Error; err != nil {
		return nil, fmt.Errorf("GetTeamByID: %w", err)
	}
	return team, nil
}

// FindTeamsByOrgID returns one page of teams belonging to orgID.
func FindTeamsByOrgID(db *gorm.DB, orgID int64, offset, limit int) ([]*Team, error) {
	teams := make([]*Team, 0, limit)
	if err := db.Where("org_id = ?", orgID).
		Order("id").
		Offset(offset).
		Limit(limit).
		Find(&teams).Error; err != nil {
		return nil, fmt.Errorf("FindTeamsByOrgID: %w", err)
	}
	return teams, nil
}
