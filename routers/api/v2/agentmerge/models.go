// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package agentmerge

import "time"

// TODO: the agent-merge enrollment is not persisted yet, so this file holds the
// GitHub-compatible payloads instead of GORM models. Add the enrollment model
// with its TableName and db *gorm.DB query helpers once the table exists.

// AgentMerge actions that an agent may perform on an enrolled pull request.
const (
	AgentMergeActionFixCI                 = "fix_ci"
	AgentMergeActionResolveMergeConflicts = "resolve_merge_conflicts"
)

// User identifies the user who enrolled a pull request.
type User struct {
	ID int64 `json:"id"`
}

// Configuration is the Agent Merge enrollment of a pull request.
type Configuration struct {
	AllowedActions []string  `json:"allowed_actions"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	User           *User     `json:"user,omitempty"`
}

// EnrollmentRequest is the body of a PUT enrollment request.
type EnrollmentRequest struct {
	AllowedActions []string `json:"allowed_actions"`
}
