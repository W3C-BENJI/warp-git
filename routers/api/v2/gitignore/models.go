// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package gitignore

// TODO: gitignore templates are static option files (options/gitignore), not
// GORM tables, so this file only holds the response DTO. Add the remaining
// payloads here if the group ever gains DB-backed endpoints.

// TemplateInfo is the name and content of a gitignore template.
type TemplateInfo struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}
