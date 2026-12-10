// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codesecurity

import (
	"fmt"
	"strings"

	user_model "gitea.dev/models/user"

	"gorm.io/gorm"
)

// TODO: code security configurations have no persisted table in Gitea yet, so
// this file holds the GitHub-compatible DTOs plus projections of the existing
// user and repository tables used to resolve the org/repo scope. Port a
// Configuration model and its query helpers once one is added.

// Configuration is the API representation of an organization's
// code security configuration.
type Configuration struct {
	ID                            int64  `json:"id"`
	Name                          string `json:"name"`
	TargetType                    string `json:"target_type"`
	Enforcement                   string `json:"enforcement"`
	Description                   string `json:"description,omitempty"`
	SecretScanning                bool   `json:"secret_scanning"`
	SecretScanningPushProtection  bool   `json:"secret_scanning_push_protection"`
	PrivateVulnerabilityReporting bool   `json:"private_vulnerability_reporting"`
	CodeScanningDefaultSetup      bool   `json:"code_scanning_default_setup"`
	DependabotAlerts              bool   `json:"dependabot_alerts"`
	DependabotSecurityUpdates     bool   `json:"dependabot_security_updates"`
}

// ConfigurationRepositories is the response payload for the repositories
// attached to a configuration.
type ConfigurationRepositories struct {
	TotalCount   int64                      `json:"total_count"`
	Repositories []*ConfigurationRepository `json:"repositories"`
}

// ConfigurationRepository is one repository attached to a configuration.
type ConfigurationRepository struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	Private       bool   `json:"private"`
	Configuration string `json:"configuration,omitempty"`
}

// Organization is a read-only projection of the shared user table.
type Organization struct {
	ID        int64  `gorm:"primaryKey"`
	LowerName string `gorm:"uniqueIndex"`
	Name      string `gorm:"uniqueIndex"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Organization) TableName() string {
	return "user"
}

// Repository is a read-only projection of the repository table.
type Repository struct {
	ID        int64 `gorm:"primaryKey"`
	OwnerID   int64 `gorm:"uniqueIndex:UQE_repository_s,priority:1;index"`
	OwnerName string
	LowerName string `gorm:"uniqueIndex:UQE_repository_s,priority:2;index"`
	Name      string `gorm:"index"`
	IsPrivate bool   `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Repository) TableName() string {
	return "repository"
}

// GetOrganizationByName resolves an organization by its case-insensitive name.
func GetOrganizationByName(db *gorm.DB, name string) (*Organization, error) {
	org := &Organization{}
	if err := db.Where("lower_name = ? AND type = ?", strings.ToLower(name), user_model.UserTypeOrganization).First(org).Error; err != nil {
		return nil, fmt.Errorf("GetOrganizationByName: %w", err)
	}
	return org, nil
}

// GetRepositoryByOwnerAndName resolves a repository by owner and name.
func GetRepositoryByOwnerAndName(db *gorm.DB, owner, name string) (*Repository, error) {
	repo := &Repository{}
	if err := db.Where("owner_name = ? AND lower_name = ?", owner, strings.ToLower(name)).First(repo).Error; err != nil {
		return nil, fmt.Errorf("GetRepositoryByOwnerAndName: %w", err)
	}
	return repo, nil
}
