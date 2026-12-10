// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package dependabot

import "time"

// TODO: dependabot has no Gitea tables yet, so this package only defines the
// request/response DTOs. Add the alert, secret and repository-access models
// here with TableName methods once persistence is introduced.

// Alert is a single dependency alert.
type Alert struct {
	Number       int64     `json:"number"`
	State        string    `json:"state"`
	URL          string    `json:"url"`
	HTMLURL      string    `json:"html_url"`
	PackageName  string    `json:"package_name"`
	Severity     string    `json:"severity"`
	ManifestPath string    `json:"manifest_path"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	FixedAt      time.Time `json:"fixed_at,omitzero"`
	DismissedAt  time.Time `json:"dismissed_at,omitzero"`
}

// Secret is a secret without its value.
type Secret struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PublicKey is the public key used to encrypt a secret value.
type PublicKey struct {
	KeyID string `json:"key_id"`
	Key   string `json:"key"`
}

// RepositoryAccess describes which repositories dependabot may access.
type RepositoryAccess struct {
	DefaultLevel string `json:"default_level"`
	AccessLevel  string `json:"access_level,omitempty"`
}

// RunnerSettings controls the self-hosted runner for dependabot.
type RunnerSettings struct {
	Enabled bool `json:"enabled"`
}
