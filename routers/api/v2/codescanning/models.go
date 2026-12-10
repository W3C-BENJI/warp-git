// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codescanning

import "time"

// TODO: the codescanning API group has no database tables or GORM models yet,
// so this file holds the request/response DTOs instead of shared models. Port
// alert, analysis and CodeQL database tables here once they exist and add the
// matching query helpers.

// TODO: add DTOs for autofix, SARIF uploads, variant analyses, default setup
// and AI scan enablement when those endpoints are wired.

// Alert is the GitHub-compatible code scanning alert payload.
type Alert struct {
	Number             int64         `json:"number"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
	URL                string        `json:"url"`
	HTMLURL            string        `json:"html_url"`
	State              string        `json:"state"`
	DismissedBy        *User         `json:"dismissed_by,omitempty"`
	DismissedAt        *time.Time    `json:"dismissed_at,omitempty"`
	DismissedReason    *string       `json:"dismissed_reason,omitempty"`
	DismissedComment   *string       `json:"dismissed_comment,omitempty"`
	Rule               Rule          `json:"rule"`
	Tool               Tool          `json:"tool"`
	MostRecentInstance AlertInstance `json:"most_recent_instance"`
}

// User identifies the user who dismissed an alert.
type User struct {
	Login string `json:"login"`
	ID    int64  `json:"id"`
}

// Rule describes the rule that produced an alert.
type Rule struct {
	ID                    string   `json:"id"`
	Name                  string   `json:"name"`
	Severity              string   `json:"severity"`
	SecuritySeverityLevel string   `json:"security_severity_level,omitempty"`
	Description           string   `json:"description"`
	Tags                  []string `json:"tags,omitempty"`
}

// Tool describes the analysis tool that produced an alert.
type Tool struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	GUID    string `json:"guid,omitempty"`
}

// AlertInstance is one occurrence of an alert in a ref.
type AlertInstance struct {
	Ref         string        `json:"ref"`
	AnalysisKey string        `json:"analysis_key,omitempty"`
	Environment string        `json:"environment,omitempty"`
	Category    string        `json:"category,omitempty"`
	State       string        `json:"state"`
	CommitSHA   string        `json:"commit_sha"`
	Message     AlertMessage  `json:"message"`
	Location    AlertLocation `json:"location"`
}

// AlertMessage is the human-readable alert message.
type AlertMessage struct {
	Text string `json:"text"`
}

// AlertLocation points at the affected source range.
type AlertLocation struct {
	Path        string `json:"path"`
	StartLine   int    `json:"start_line,omitempty"`
	EndLine     int    `json:"end_line,omitempty"`
	StartColumn int    `json:"start_column,omitempty"`
	EndColumn   int    `json:"end_column,omitempty"`
}

// Analysis is the GitHub-compatible completed analysis payload.
type Analysis struct {
	ID           int64     `json:"id"`
	Ref          string    `json:"ref"`
	CommitSHA    string    `json:"commit_sha"`
	AnalysisKey  string    `json:"analysis_key,omitempty"`
	Environment  string    `json:"environment"`
	Category     string    `json:"category,omitempty"`
	Error        string    `json:"error,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	ResultsCount int       `json:"results_count"`
	RulesCount   int       `json:"rules_count"`
	URL          string    `json:"url"`
	SARIFID      string    `json:"sarif_id,omitempty"`
	Tool         Tool      `json:"tool"`
}

// CodeQLDatabase is the GitHub-compatible CodeQL database payload.
type CodeQLDatabase struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Language    string    `json:"language"`
	Uploader    string    `json:"uploader"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	URL         string    `json:"url"`
}
