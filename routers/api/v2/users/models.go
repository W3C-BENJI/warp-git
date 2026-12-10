// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package users

import (
	"fmt"

	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the remaining user models (Follow, SSHSigningKey, SocialAccount,
// IssueField, IssueType, ...) once their endpoints move into this package.

// User represents an individual user, bot or organization.
type User struct {
	ID                           int64  `gorm:"primaryKey"`
	LowerName                    string `gorm:"uniqueIndex;not null"`
	Name                         string `gorm:"uniqueIndex;not null"`
	FullName                     string
	Email                        string `gorm:"not null"`
	KeepEmailPrivate             bool
	EmailNotificationsPreference string `gorm:"type:varchar(20);not null;default:'enabled'"`
	Passwd                       string `gorm:"not null"`
	PasswdHashAlgo               string `gorm:"not null;default:'argon2'"`
	MustChangePassword           bool   `gorm:"not null;default:false"`
	LoginType                    int
	LoginSource                  int64 `gorm:"not null;default:0"`
	LoginName                    string
	Type                         int
	Location                     string
	Website                      string
	Rands                        string `gorm:"type:varchar(32)"`
	Salt                         string `gorm:"type:varchar(32)"`
	Language                     string `gorm:"type:varchar(5)"`
	Description                  string
	CreatedUnix                  timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix                  timeutil.TimeStamp `gorm:"index"`
	LastLoginUnix                timeutil.TimeStamp `gorm:"index"`
	LastRepoVisibility           bool
	MaxRepoCreation              int  `gorm:"not null;default:-1"`
	IsActive                     bool `gorm:"index"`
	IsAdmin                      bool
	IsRestricted                 bool `gorm:"not null;default:false"`
	AllowGitHook                 bool
	AllowImportLocal             bool
	AllowCreateOrganization      bool   `gorm:"default:true"`
	ProhibitLogin                bool   `gorm:"not null;default:false"`
	Avatar                       string `gorm:"type:varchar(2048);not null"`
	AvatarEmail                  string `gorm:"not null"`
	UseCustomAvatar              bool
	NumFollowers                 int
	NumFollowing                 int `gorm:"not null;default:0"`
	NumStars                     int
	NumRepos                     int
	NumTeams                     int
	NumMembers                   int
	Visibility                   int    `gorm:"not null;default:0"`
	RepoAdminChangeTeamAccess    bool   `gorm:"not null;default:false"`
	DiffViewStyle                string `gorm:"not null;default:''"`
	Theme                        string `gorm:"not null;default:''"`
	KeepActivityPrivate          bool   `gorm:"not null;default:false"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (User) TableName() string {
	return "user"
}

// EmailAddress lists every email address of a user, including the primary one.
type EmailAddress struct {
	ID          int64  `gorm:"primaryKey"`
	UID         int64  `gorm:"index;not null"`
	Email       string `gorm:"uniqueIndex;not null"`
	LowerEmail  string `gorm:"uniqueIndex;not null"`
	IsActivated bool
	IsPrimary   bool `gorm:"not null;default:false"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (EmailAddress) TableName() string {
	return "email_address"
}

// Blocking represents a user blocking another user.
type Blocking struct {
	ID          int64              `gorm:"primaryKey"`
	BlockerID   int64              `gorm:"uniqueIndex:UQE_user_blocking_s,priority:1"`
	BlockeeID   int64              `gorm:"uniqueIndex:UQE_user_blocking_s,priority:2"`
	Note        string             `gorm:"type:text"`
	CreatedUnix timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Blocking) TableName() string {
	return "user_blocking"
}

// PublicKey represents a user or deploy SSH public key.
type PublicKey struct {
	ID            int64 `gorm:"primaryKey"`
	OwnerID       int64 `gorm:"index;not null"`
	Name          string
	Fingerprint   string `gorm:"index;not null"`
	Content       string `gorm:"type:text;not null"`
	Mode          int    `gorm:"not null;default:2"`
	Type          int    `gorm:"not null;default:1"`
	LoginSourceID int64  `gorm:"not null;default:0"`
	CreatedUnix   timeutil.TimeStamp
	UpdatedUnix   timeutil.TimeStamp
	Verified      bool `gorm:"not null;default:false"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (PublicKey) TableName() string {
	return "public_key"
}

// GPGKey represents a GPG key.
type GPGKey struct {
	ID                int64  `gorm:"primaryKey"`
	OwnerID           int64  `gorm:"index;not null"`
	KeyID             string `gorm:"index;type:char(16);not null"`
	PrimaryKeyID      string `gorm:"type:char(16)"`
	Content           string `gorm:"type:text;not null"`
	CreatedUnix       timeutil.TimeStamp
	ExpiredUnix       timeutil.TimeStamp
	AddedUnix         timeutil.TimeStamp
	Verified          bool `gorm:"not null;default:false"`
	CanSign           bool
	CanEncryptComms   bool
	CanEncryptStorage bool
	CanCertify        bool
	SubsKey           []*GPGKey       `gorm:"-"`
	Emails            []*EmailAddress `gorm:"serializer:json;type:text"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (GPGKey) TableName() string {
	return "gpg_key"
}

// GetUserByID returns the user with the given id.
func GetUserByID(db *gorm.DB, id int64) (*User, error) {
	user := &User{}
	if err := db.First(user, id).Error; err != nil {
		return nil, fmt.Errorf("GetUserByID: %w", err)
	}
	return user, nil
}

// FindUsers returns one page of users.
func FindUsers(db *gorm.DB, offset, limit int) ([]*User, error) {
	users := make([]*User, 0, limit)
	if err := db.Order("id").Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("FindUsers: %w", err)
	}
	return users, nil
}
