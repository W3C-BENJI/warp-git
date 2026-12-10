// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package packages

import (
	"fmt"
	"strings"

	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the remaining package models (PackageFile, PackageProperty,
// PackageBlob, PackageCleanupRule, ...) when their endpoints move into this
// package.

// Type of a package.
type Type string

const (
	TypeCargo     Type = "cargo"
	TypeContainer Type = "container"
	TypeGeneric   Type = "generic"
	TypeGo        Type = "go"
	TypeHelm      Type = "helm"
	TypeNpm       Type = "npm"
	TypeRubyGems  Type = "rubygems"
	TypeSwift     Type = "swift"
)

// Package represents a package.
type Package struct {
	ID               int64  `gorm:"primaryKey"`
	OwnerID          int64  `gorm:"uniqueIndex:UQE_package_s,priority:1;index;not null"`
	RepoID           int64  `gorm:"index"`
	Type             Type   `gorm:"uniqueIndex:UQE_package_s,priority:2;index;not null"`
	Name             string `gorm:"not null"`
	LowerName        string `gorm:"uniqueIndex:UQE_package_s,priority:3;index;not null"`
	SemverCompatible bool   `gorm:"not null;default:false"`
	IsInternal       bool   `gorm:"not null;default:false"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Package) TableName() string {
	return "package"
}

// PackageVersion represents a package version.
type PackageVersion struct {
	ID            int64              `gorm:"primaryKey"`
	PackageID     int64              `gorm:"uniqueIndex:UQE_package_version_s,priority:1;index;not null"`
	CreatorID     int64              `gorm:"not null;default:0"`
	Version       string             `gorm:"not null"`
	LowerVersion  string             `gorm:"uniqueIndex:UQE_package_version_s,priority:2;index;not null"`
	CreatedUnix   timeutil.TimeStamp `gorm:"index;not null"`
	IsInternal    bool               `gorm:"index;not null;default:false"`
	MetadataJSON  string             `gorm:"type:text"`
	DownloadCount int64              `gorm:"not null;default:0"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (PackageVersion) TableName() string {
	return "package_version"
}

// GetPackageByName returns the non-internal package of the given type and name.
func GetPackageByName(db *gorm.DB, ownerID int64, packageType Type, name string) (*Package, error) {
	p := &Package{}
	if err := db.Where("owner_id = ? AND type = ? AND lower_name = ? AND is_internal = ?",
		ownerID, packageType, strings.ToLower(name), false).
		First(p).Error; err != nil {
		return nil, fmt.Errorf("GetPackageByName: %w", err)
	}
	return p, nil
}

// FindPackageVersionsByPackageID returns one page of versions for packageID.
func FindPackageVersionsByPackageID(db *gorm.DB, packageID int64, offset, limit int) ([]*PackageVersion, error) {
	versions := make([]*PackageVersion, 0, limit)
	if err := db.Where("package_id = ?", packageID).
		Order("created_unix DESC, id DESC").
		Offset(offset).
		Limit(limit).
		Find(&versions).Error; err != nil {
		return nil, fmt.Errorf("FindPackageVersionsByPackageID: %w", err)
	}
	return versions, nil
}
