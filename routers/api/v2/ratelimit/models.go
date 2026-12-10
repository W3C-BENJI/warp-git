// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package ratelimit

// TODO: the ratelimit group has no database tables. These are the payloads of
// the GitHub-compatible GET /rate_limit response; the values will come from the
// rate-limit middleware once it exists in this tree, so there are no GORM models
// or query helpers here.

// RateLimit is one bucket of the rate limit response.
type RateLimit struct {
	Limit     int    `json:"limit"`
	Remaining int    `json:"remaining"`
	Reset     int64  `json:"reset"`
	Used      int    `json:"used"`
	Resource  string `json:"resource,omitempty"`
}

// Resources groups the rate limit buckets by resource.
type Resources struct {
	Core                      *RateLimit `json:"core,omitempty"`
	Search                    *RateLimit `json:"search,omitempty"`
	GraphQL                   *RateLimit `json:"graphql,omitempty"`
	IntegrationManifest       *RateLimit `json:"integration_manifest,omitempty"`
	SourceImport              *RateLimit `json:"source_import,omitempty"`
	CodeScanningUpload        *RateLimit `json:"code_scanning_upload,omitempty"`
	ActionsRunnerRegistration *RateLimit `json:"actions_runner_registration,omitempty"`
	SCIM                      *RateLimit `json:"scim,omitempty"`
	DependencySnapshots       *RateLimit `json:"dependency_snapshots,omitempty"`
	CodeSearch                *RateLimit `json:"code_search,omitempty"`
	AuditLog                  *RateLimit `json:"audit_log,omitempty"`
}

// Response is the body of GET /rate_limit.
type Response struct {
	Resources *Resources `json:"resources,omitempty"`
	Rate      *RateLimit `json:"rate,omitempty"`
}
