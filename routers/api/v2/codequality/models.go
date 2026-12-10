// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codequality

import "time"

// TODO: the codequality group has no GORM tables yet, so this file holds the v2
// request and response DTOs. Port the finding and setup storage models here once
// their tables are added to models/.
// TODO: port the update-setup payload and the remaining finding fields when
// their endpoints are implemented.

// Finding is one code quality finding reported for a repository.
type Finding struct {
	Number      int64           `json:"number"`
	State       string          `json:"state"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Severity    string          `json:"severity"`
	Rule        FindingRule     `json:"rule"`
	Location    FindingLocation `json:"location"`
	HTMLURL     string          `json:"html_url"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// FindingRule identifies the rule that produced a finding.
type FindingRule struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Help        string `json:"help"`
}

// FindingLocation points at the source range of a finding.
type FindingLocation struct {
	Path        string `json:"path"`
	StartLine   int    `json:"start_line"`
	EndLine     int    `json:"end_line"`
	StartColumn int    `json:"start_column"`
	EndColumn   int    `json:"end_column"`
}

// FindingList is the paginated response envelope for findings.
type FindingList struct {
	TotalCount int64      `json:"total_count"`
	Findings   []*Finding `json:"findings"`
}

// Setup describes the code quality configuration of a repository.
type Setup struct {
	State string `json:"state"`
}
