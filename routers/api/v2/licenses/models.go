// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package licenses

import (
	"fmt"

	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the remaining repository license models once their endpoints move
// into this package.

// RepoLicense records a license file detected in a repository.
type RepoLicense struct {
	ID          int64 `gorm:"primaryKey"`
	RepoID      int64 `gorm:"not null;uniqueIndex:UQE_repo_license_path,priority:1"`
	CommitID    string
	License     string             `gorm:"size:255;not null;uniqueIndex:UQE_repo_license_path,priority:2"`
	LicensePath string             `gorm:"size:255;not null;default:'LICENSE';uniqueIndex:UQE_repo_license_path,priority:3"`
	CreatedUnix timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (RepoLicense) TableName() string {
	return "repo_license"
}

// FindRepoLicensesByRepoID returns every license detected in repoID, ordered by license.
func FindRepoLicensesByRepoID(db *gorm.DB, repoID int64) ([]*RepoLicense, error) {
	licenses := make([]*RepoLicense, 0, 4)
	if err := db.Where("repo_id = ?", repoID).
		Order("license").
		Find(&licenses).Error; err != nil {
		return nil, fmt.Errorf("FindRepoLicensesByRepoID: %w", err)
	}
	return licenses, nil
}

// FindRepoLicenseByRepoIDAndLicense returns one detected license of repoID.
func FindRepoLicenseByRepoIDAndLicense(db *gorm.DB, repoID int64, license string) (*RepoLicense, error) {
	repoLicense := &RepoLicense{}
	if err := db.Where("repo_id = ? AND license = ?", repoID, license).First(repoLicense).Error; err != nil {
		return nil, fmt.Errorf("FindRepoLicenseByRepoIDAndLicense: %w", err)
	}
	return repoLicense, nil
}
