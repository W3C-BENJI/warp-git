// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package secretscanning

import "time"

// TODO: Gitea has no secret scanning tables yet, so this file only holds the
// GitHub-compatible request/response DTOs. Add the alert, custom pattern and
// dry run models with TableName methods once persistence is introduced, plus
// the pattern configuration, scan history and push protection bypass DTOs when
// their routes leave the shared echo fallback.

// User is the user reference embedded in alert payloads.
type User struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
}

// Repository is the repository reference embedded in alert payloads.
type Repository struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Private  bool   `json:"private"`
	HTMLURL  string `json:"html_url"`
}

// AlertLocation is one place where a secret was detected.
type AlertLocation struct {
	Path        string `json:"path"`
	StartLine   int    `json:"start_line"`
	EndLine     int    `json:"end_line"`
	StartColumn int    `json:"start_column"`
	EndColumn   int    `json:"end_column"`
	BlobSHA     string `json:"blob_sha"`
	BlobURL     string `json:"blob_url"`
	CommitSHA   string `json:"commit_sha"`
	CommitURL   string `json:"commit_url"`
}

// Alert is a single secret scanning alert.
type Alert struct {
	Number                   int64          `json:"number"`
	CreatedAt                time.Time      `json:"created_at"`
	UpdatedAt                time.Time      `json:"updated_at"`
	URL                      string         `json:"url"`
	HTMLURL                  string         `json:"html_url"`
	LocationsURL             string         `json:"locations_url"`
	State                    string         `json:"state"`
	Resolution               string         `json:"resolution,omitempty"`
	ResolutionComment        string         `json:"resolution_comment,omitempty"`
	ResolvedAt               *time.Time     `json:"resolved_at,omitempty"`
	ResolvedBy               *User          `json:"resolved_by,omitempty"`
	SecretType               string         `json:"secret_type"`
	SecretTypeDisplayName    string         `json:"secret_type_display_name"`
	Secret                   string         `json:"secret"`
	Repository               *Repository    `json:"repository,omitempty"`
	PushProtectionBypassed   bool           `json:"push_protection_bypassed"`
	PushProtectionBypassedBy *User          `json:"push_protection_bypassed_by,omitempty"`
	PushProtectionBypassedAt *time.Time     `json:"push_protection_bypassed_at,omitempty"`
	Validity                 string         `json:"validity"`
	PubliclyLeaked           bool           `json:"publicly_leaked"`
	MultiRepo                bool           `json:"multi_repo"`
	IsBase64Encoded          bool           `json:"is_base64_encoded"`
	FirstLocationDetected    *AlertLocation `json:"first_location_detected,omitempty"`
	HasMoreLocations         bool           `json:"has_more_locations"`
}

// CustomPattern is a user-defined detection pattern.
type CustomPattern struct {
	ID                    int64     `json:"id"`
	Name                  string    `json:"name"`
	Pattern               string    `json:"pattern"`
	Slug                  string    `json:"slug"`
	State                 string    `json:"state"`
	PushProtectionEnabled bool      `json:"push_protection_enabled"`
	StartDelimiter        *string   `json:"start_delimiter"`
	EndDelimiter          *string   `json:"end_delimiter"`
	MustMatch             []string  `json:"must_match"`
	MustNotMatch          []string  `json:"must_not_match"`
	DryRun                *DryRun   `json:"dry_run,omitempty"`
	Version               string    `json:"custom_pattern_version,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

// DryRun reports the state of a bulk custom pattern dry run.
type DryRun struct {
	DryRunID   int64            `json:"dry_run_id"`
	Status     string           `json:"status"`
	MatchCount int64            `json:"match_count"`
	TotalRepos int              `json:"total_repos,omitempty"`
	StartedAt  *time.Time       `json:"started_at"`
	FinishedAt *time.Time       `json:"finished_at"`
	Patterns   []*DryRunPattern `json:"patterns,omitempty"`
}

// DryRunPattern is the per-pattern result of a bulk dry run.
type DryRunPattern struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Version    string  `json:"custom_pattern_version"`
	Status     string  `json:"status"`
	MatchCount int64   `json:"match_count"`
	Reason     *string `json:"reason"`
}

// CustomPatterns is the bulk create response envelope.
type CustomPatterns struct {
	CreatedPatterns []*CustomPattern `json:"created_patterns"`
}
