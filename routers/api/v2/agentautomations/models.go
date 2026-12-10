// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package agentautomations

import "time"

// TODO: agent automations have no GORM tables in models/* yet, so this file
// holds the GitHub-compatible request/response DTOs instead. Replace them with
// ported models (each with TableName) and db *gorm.DB query helpers once the
// schema exists.

// Automation is an automation configured for a user or repository.
type Automation struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Trigger     string    `json:"trigger"`
	Tool        string    `json:"tool"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AutomationTag is a reusable tag that classifies automations of a repository.
type AutomationTag struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Color       string    `json:"color"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AutomationRevision is one historical revision of an automation.
type AutomationRevision struct {
	ID           int64     `json:"id"`
	AutomationID int64     `json:"automation_id"`
	Revision     int64     `json:"revision"`
	Author       string    `json:"author"`
	CreatedAt    time.Time `json:"created_at"`
}

// AutomationTask is one queued or finished run of an automation.
type AutomationTask struct {
	ID           int64      `json:"id"`
	AutomationID int64      `json:"automation_id"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
}

// AutomationTool describes a tool that automations of a repository may run.
type AutomationTool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// AutomationTrigger describes an event that may start an automation.
type AutomationTrigger struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
