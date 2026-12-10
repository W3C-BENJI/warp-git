// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package agents

import (
	"fmt"

	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the selected-repository links and the remaining agent tables once
// their endpoints move into this package.

// Secret represents an encrypted actions secret scoped to an org or repository.
type Secret struct {
	ID          int64              `gorm:"primaryKey"`
	OwnerID     int64              `gorm:"not null;uniqueIndex:UQE_secret_owner_repo_name,priority:1"`
	RepoID      int64              `gorm:"not null;default:0;uniqueIndex:UQE_secret_owner_repo_name,priority:2"`
	Name        string             `gorm:"not null;uniqueIndex:UQE_secret_owner_repo_name,priority:3"`
	Data        string             `gorm:"type:text"`
	Description string             `gorm:"type:text"`
	CreatedUnix timeutil.TimeStamp `gorm:"not null"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Secret) TableName() string {
	return "secret"
}

// ActionVariable represents a plaintext actions variable scoped to an org or repository.
type ActionVariable struct {
	ID          int64              `gorm:"primaryKey"`
	OwnerID     int64              `gorm:"uniqueIndex:UQE_action_variable_owner_repo_name,priority:1"`
	RepoID      int64              `gorm:"index;uniqueIndex:UQE_action_variable_owner_repo_name,priority:2"`
	Name        string             `gorm:"not null;uniqueIndex:UQE_action_variable_owner_repo_name,priority:3"`
	Data        string             `gorm:"type:text;not null"`
	Description string             `gorm:"type:text"`
	CreatedUnix timeutil.TimeStamp `gorm:"not null"`
	UpdatedUnix timeutil.TimeStamp
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (ActionVariable) TableName() string {
	return "action_variable"
}

// PublicKey is the key clients use to encrypt secret values before upload.
type PublicKey struct {
	KeyID string `json:"key_id"`
	Key   string `json:"key"`
}

// FindSecrets returns one page of the secrets that match an owner or repository scope.
func FindSecrets(db *gorm.DB, ownerID, repoID int64, offset, limit int) ([]*Secret, int64, error) {
	var total int64
	if err := db.Model(&Secret{}).
		Where("owner_id = ? AND repo_id = ?", ownerID, repoID).
		Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("FindSecrets: %w", err)
	}

	secrets := make([]*Secret, 0, limit)
	if err := db.Where("owner_id = ? AND repo_id = ?", ownerID, repoID).
		Order("name").
		Offset(offset).
		Limit(limit).
		Find(&secrets).Error; err != nil {
		return nil, 0, fmt.Errorf("FindSecrets: %w", err)
	}
	return secrets, total, nil
}

// FindVariables returns one page of the variables that match an owner or repository scope.
func FindVariables(db *gorm.DB, ownerID, repoID int64, offset, limit int) ([]*ActionVariable, int64, error) {
	var total int64
	if err := db.Model(&ActionVariable{}).
		Where("owner_id = ? AND repo_id = ?", ownerID, repoID).
		Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("FindVariables: %w", err)
	}

	variables := make([]*ActionVariable, 0, limit)
	if err := db.Where("owner_id = ? AND repo_id = ?", ownerID, repoID).
		Order("name").
		Offset(offset).
		Limit(limit).
		Find(&variables).Error; err != nil {
		return nil, 0, fmt.Errorf("FindVariables: %w", err)
	}
	return variables, total, nil
}
