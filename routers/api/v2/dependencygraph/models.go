// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package dependencygraph

import "time"

// TODO: the dependency graph group has no dedicated database tables yet, so
// this file holds the request/response DTOs. Move snapshot persistence to a
// GORM model here with a TableName method once its storage table exists.

// SnapshotRequest is the dependency submission payload posted by package
// managers and dependency submission actions.
type SnapshotRequest struct {
	Version   int                         `json:"version"`
	Job       SnapshotJob                 `json:"job"`
	SHA       string                      `json:"sha"`
	Ref       string                      `json:"ref"`
	Detector  SnapshotDetector            `json:"detector"`
	Metadata  map[string]any              `json:"metadata,omitempty"`
	Manifests map[string]SnapshotManifest `json:"manifests"`
	Scanned   time.Time                   `json:"scanned"`
}

// SnapshotJob identifies the run that submitted a snapshot.
type SnapshotJob struct {
	Correlator string `json:"correlator"`
	ID         string `json:"id"`
	HTMLURL    string `json:"html_url"`
}

// SnapshotDetector identifies the tool that produced a snapshot.
type SnapshotDetector struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	URL     string `json:"url"`
}

// SnapshotManifest groups the resolved packages of one manifest file.
type SnapshotManifest struct {
	Name     string                     `json:"name"`
	File     SnapshotManifestFile       `json:"file"`
	Metadata map[string]any             `json:"metadata,omitempty"`
	Resolved map[string]ResolvedPackage `json:"resolved"`
}

// SnapshotManifestFile locates a manifest inside the repository.
type SnapshotManifestFile struct {
	SourceLocation string `json:"source_location"`
}

// ResolvedPackage is one dependency resolved from a manifest.
type ResolvedPackage struct {
	PackageURL   string   `json:"package_url"`
	Relationship string   `json:"relationship"`
	Scope        string   `json:"scope"`
	Dependencies []string `json:"dependencies,omitempty"`
}

// SnapshotResponse is returned after a snapshot is accepted.
type SnapshotResponse struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Message   string    `json:"message"`
	Result    string    `json:"result"`
}

// DiffResponse is returned by the dependency graph comparison endpoint.
type DiffResponse struct {
	ChangeType string       `json:"change_type"`
	Changes    []DiffChange `json:"changes"`
}

// DiffChange describes one package change between two refs.
type DiffChange struct {
	ChangeType          string          `json:"change_type"`
	Manifest            string          `json:"manifest"`
	Ecosystem           string          `json:"ecosystem"`
	Name                string          `json:"name"`
	Version             string          `json:"version"`
	PackageURL          string          `json:"package_url"`
	License             string          `json:"license"`
	SourceRepositoryURL string          `json:"source_repository_url"`
	Vulnerabilities     []Vulnerability `json:"vulnerabilities"`
}

// Vulnerability is one advisory affecting a changed package.
type Vulnerability struct {
	Severity        string `json:"severity"`
	AdvisoryGHSAID  string `json:"advisory_ghsa_id"`
	AdvisorySummary string `json:"advisory_summary"`
	AdvisoryURL     string `json:"advisory_url"`
}

// SBOMResponse wraps the SPDX document exported for a repository.
type SBOMResponse struct {
	SBOM map[string]any `json:"sbom"`
}

// SBOMReportResponse describes an asynchronous SBOM report.
type SBOMReportResponse struct {
	SBOMURL   string    `json:"sbom_url"`
	ReportID  string    `json:"report_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
