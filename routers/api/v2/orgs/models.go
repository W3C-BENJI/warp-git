// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package orgs

import (
	"strings"

	"gitea.dev/models/perm"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/structs"
	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the remaining org/team models (TeamUnit, TeamRepo, TeamInvite,
// OrgWorktime) once their endpoints are implemented.

// Organization reads organization rows from the shared user table.
type Organization struct {
	ID                        int64  `gorm:"primaryKey"`
	LowerName                 string `gorm:"uniqueIndex"`
	Name                      string `gorm:"uniqueIndex"`
	FullName                  string
	Email                     string `gorm:"not null"`
	KeepEmailPrivate          bool
	Type                      user_model.UserType
	Location                  string
	Website                   string
	Description               string
	CreatedUnix               timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix               timeutil.TimeStamp `gorm:"index"`
	LastLoginUnix             timeutil.TimeStamp `gorm:"index"`
	MaxRepoCreation           int                `gorm:"not null;default:-1"`
	IsActive                  bool               `gorm:"index"`
	IsAdmin                   bool
	IsRestricted              bool   `gorm:"not null;default:false"`
	ProhibitLogin             bool   `gorm:"not null;default:false"`
	Avatar                    string `gorm:"size:2048;not null"`
	AvatarEmail               string `gorm:"not null"`
	UseCustomAvatar           bool
	NumFollowers              int
	NumFollowing              int `gorm:"not null;default:0"`
	NumStars                  int
	NumRepos                  int
	NumTeams                  int
	NumMembers                int
	Visibility                structs.VisibleType `gorm:"not null;default:0"`
	RepoAdminChangeTeamAccess bool                `gorm:"not null;default:false"`
}

func (Organization) TableName() string {
	return "user"
}

// Team represents an organization team.
type Team struct {
	ID                      int64  `gorm:"primaryKey"`
	OrgID                   int64  `gorm:"index;uniqueIndex:team_org_lower_name"`
	LowerName               string `gorm:"uniqueIndex:team_org_lower_name"`
	Name                    string
	Description             string
	AccessMode              perm.AccessMode `gorm:"column:authorize"`
	NumRepos                int
	NumMembers              int
	IncludesAllRepositories bool                `gorm:"not null;default:false"`
	CanCreateOrgRepo        bool                `gorm:"not null;default:false"`
	Visibility              structs.VisibleType `gorm:"not null;default:2"`
}

func (Team) TableName() string {
	return "team"
}

// TeamUser represents a team-user relation.
type TeamUser struct {
	ID     int64 `gorm:"primaryKey"`
	OrgID  int64 `gorm:"index"`
	TeamID int64 `gorm:"uniqueIndex:team_user_team_uid"`
	UID    int64 `gorm:"index;uniqueIndex:team_user_team_uid"`
}

func (TeamUser) TableName() string {
	return "team_user"
}

// OrgUser represents an organization-user relation.
type OrgUser struct {
	ID       int64 `gorm:"primaryKey"`
	UID      int64 `gorm:"index;uniqueIndex:org_user_uid_org"`
	OrgID    int64 `gorm:"index;uniqueIndex:org_user_uid_org"`
	IsPublic bool  `gorm:"index"`
}

func (OrgUser) TableName() string {
	return "org_user"
}

// GetOrganizationByName returns the organization with the given name.
func GetOrganizationByName(db *gorm.DB, name string) (*Organization, error) {
	org := &Organization{}
	err := db.Where(&Organization{
		LowerName: strings.ToLower(name),
		Type:      user_model.UserTypeOrganization,
	}).First(org).Error
	if err != nil {
		return nil, err
	}
	return org, nil
}

// FindTeamsByOrgID returns the teams of an organization, owner team first.
func FindTeamsByOrgID(db *gorm.DB, orgID int64) ([]*Team, error) {
	teams := make([]*Team, 0, 8)
	err := db.Where("org_id = ?", orgID).
		Order("CASE WHEN name = 'Owners' THEN 0 ELSE 1 END, name").
		Find(&teams).Error
	return teams, err
}

// FindMembersByOrgID returns one page of organization members.
func FindMembersByOrgID(db *gorm.DB, orgID int64, publicOnly bool, opts ListOptions) ([]*OrgUser, error) {
	query := db.Where("org_id = ?", orgID)
	if publicOnly {
		query = query.Where("is_public = ?", true)
	}
	members := make([]*OrgUser, 0, opts.PerPage)
	err := query.Order("uid ASC").
		Limit(opts.PerPage).
		Offset((opts.Page - 1) * opts.PerPage).
		Find(&members).Error
	return members, err
}
