// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package credentials

import (
	"fmt"

	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the remaining credential tables (OAuth2Application, OAuth2Grant,
// WebAuthnCredential, PublicKey, DeployKey) once their endpoints move here.

// RevokeOption is the request body for revoking a list of credentials.
type RevokeOption struct {
	Credentials []string `json:"credentials"`
}

// AccessToken represents a personal access token that can be revoked.
type AccessToken struct {
	ID             int64 `gorm:"primaryKey"`
	UID            int64 `gorm:"index"`
	Name           string
	TokenHash      string `gorm:"uniqueIndex:UQE_access_token_token_hash"`
	TokenSalt      string
	TokenLastEight string             `gorm:"index"`
	Scope          string             `gorm:"type:text"`
	CreatedUnix    timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix    timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (AccessToken) TableName() string {
	return "access_token"
}

// GetAccessTokenByHash returns the access token matching the sha256 hash.
func GetAccessTokenByHash(db *gorm.DB, hash string) (*AccessToken, error) {
	token := &AccessToken{}
	if err := db.Where("token_hash = ?", hash).First(token).Error; err != nil {
		return nil, fmt.Errorf("GetAccessTokenByHash: %w", err)
	}
	return token, nil
}

// DeleteAccessTokensByHashes revokes every access token whose hash is listed.
func DeleteAccessTokensByHashes(db *gorm.DB, hashes []string) (int64, error) {
	if len(hashes) == 0 {
		return 0, nil
	}
	result := db.Where("token_hash IN ?", hashes).Delete(&AccessToken{})
	if result.Error != nil {
		return 0, fmt.Errorf("DeleteAccessTokensByHashes: %w", result.Error)
	}
	return result.RowsAffected, nil
}
