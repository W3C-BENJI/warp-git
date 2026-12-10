// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"fmt"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the remaining auth models (Session, OAuth2Application,
// OAuth2Grant, TwoFactor, WebAuthnCredential) once login, refresh and switch
// move into this package.

// AccessToken represents a personal access token.
type AccessToken struct {
	ID                int64 `gorm:"primaryKey"`
	UID               int64 `gorm:"index"`
	Name              string
	Token             string `gorm:"-"`
	TokenHash         string `gorm:"uniqueIndex"`
	TokenSalt         string
	TokenLastEight    string `gorm:"index;column:token_last_eight"`
	Scope             auth_model.AccessTokenScope
	CreatedUnix       timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix       timeutil.TimeStamp `gorm:"index"`
	HasRecentActivity bool               `gorm:"-"`
	HasUsed           bool               `gorm:"-"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (AccessToken) TableName() string {
	return "access_token"
}

// Token represents a rotating browser session token.
type Token struct {
	ID                string `gorm:"primaryKey"`
	TokenHash         string
	UserID            int64              `gorm:"index"`
	ExpiresUnix       timeutil.TimeStamp `gorm:"index"`
	PreviousTokenHash string
	RotatedUnix       timeutil.TimeStamp
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Token) TableName() string {
	return "auth_token"
}

// GetAccessTokenByTokenHash returns the access token with the given hash.
func GetAccessTokenByTokenHash(db *gorm.DB, hash string) (*AccessToken, error) {
	token := &AccessToken{}
	if err := db.Where("token_hash = ?", hash).First(token).Error; err != nil {
		return nil, fmt.Errorf("GetAccessTokenByTokenHash: %w", err)
	}
	return token, nil
}

// GetAuthTokenByID returns the browser session token with the given id.
func GetAuthTokenByID(db *gorm.DB, id string) (*Token, error) {
	token := &Token{}
	if err := db.Where("id = ?", id).First(token).Error; err != nil {
		return nil, fmt.Errorf("GetAuthTokenByID: %w", err)
	}
	return token, nil
}
