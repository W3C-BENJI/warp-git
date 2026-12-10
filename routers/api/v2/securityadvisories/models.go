// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package securityadvisories

import "time"

// TODO: security advisories have no tables under models/*/* and no v1 handlers
// in this tree, so this file holds the GitHub-compatible DTOs instead. Add the
// GORM models with TableName methods and their query helpers once persistence
// exists.

// Advisory is the GitHub-compatible security advisory payload.
type Advisory struct {
	GHSAID          string                  `json:"ghsa_id"`
	CVEID           string                  `json:"cve_id,omitempty"`
	URL             string                  `json:"url"`
	HTMLURL         string                  `json:"html_url"`
	Summary         string                  `json:"summary"`
	Description     string                  `json:"description"`
	Severity        string                  `json:"severity"`
	State           string                  `json:"state,omitempty"`
	PublishedAt     *time.Time              `json:"published_at,omitempty"`
	UpdatedAt       *time.Time              `json:"updated_at,omitempty"`
	WithdrawnAt     *time.Time              `json:"withdrawn_at,omitempty"`
	Vulnerabilities []AdvisoryVulnerability `json:"vulnerabilities"`
	References      []string                `json:"references,omitempty"`
}

// AdvisoryVulnerability is one affected package range of an advisory.
type AdvisoryVulnerability struct {
	Package                AdvisoryPackage         `json:"package"`
	VulnerableVersionRange string                  `json:"vulnerable_version_range"`
	FirstPatchedVersion    *AdvisoryPatchedVersion `json:"first_patched_version,omitempty"`
}

// AdvisoryPackage identifies an affected ecosystem package.
type AdvisoryPackage struct {
	Ecosystem string `json:"ecosystem"`
	Name      string `json:"name"`
}

// AdvisoryPatchedVersion is the first version that fixes a vulnerability.
type AdvisoryPatchedVersion struct {
	Identifier string `json:"identifier"`
}

// AdvisoryComment is a comment on a repository advisory.
type AdvisoryComment struct {
	ID        int64                `json:"id"`
	Body      string               `json:"body"`
	User      *AdvisoryCommentUser `json:"user,omitempty"`
	CreatedAt time.Time            `json:"created_at"`
	UpdatedAt time.Time            `json:"updated_at"`
}

// AdvisoryCommentUser is the author of an advisory comment.
type AdvisoryCommentUser struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
}
