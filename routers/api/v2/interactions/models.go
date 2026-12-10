// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package interactions

import "time"

// TODO: the interactions API has no GORM tables in models/* yet, so this file
// holds the GitHub-compatible request/response DTOs instead. Replace them with
// ported models (each with TableName) and db *gorm.DB query helpers once the
// schema exists.

// InteractionLimit is the restriction applied to a user, organization or repository.
type InteractionLimit struct {
	Limit     string     `json:"limit"`
	Origin    string     `json:"origin"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// InteractionLimitRequest is the payload accepted by the set-restrictions endpoints.
type InteractionLimitRequest struct {
	Limit  string `json:"limit"`
	Expiry string `json:"expiry,omitempty"`
}

// PullRequestCreationCap is the pull request creation limit for a scope.
type PullRequestCreationCap struct {
	Cap       int        `json:"cap"`
	Period    string     `json:"period"`
	Origin    string     `json:"origin"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// PullRequestCreationCapRequest is the payload accepted by the update-creation-cap endpoints.
type PullRequestCreationCapRequest struct {
	Cap    int    `json:"cap"`
	Period string `json:"period,omitempty"`
}

// PullRequestBypassList names the actors that may bypass the pull request creation cap.
type PullRequestBypassList struct {
	Users  []string `json:"users"`
	Teams  []string `json:"teams"`
	Apps   []string `json:"apps"`
	Origin string   `json:"origin"`
}
