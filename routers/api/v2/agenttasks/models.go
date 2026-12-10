// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package agenttasks

import "time"

// TODO: the agenttasks endpoints are not backed by tables in models/ yet, so
// this file holds the request and response DTOs instead of GORM models. Replace
// them with GORM models and db *gorm.DB query helpers once agent task storage
// exists.

// Task is one agent task bound to a repository.
type Task struct {
	ID        int64     `json:"id"`
	RepoID    int64     `json:"repo_id"`
	Status    string    `json:"status"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatorID int64     `json:"creator_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Session is one agent session started for a resource.
type Session struct {
	ID           string    `json:"id"`
	ResourceType string    `json:"resource_type"`
	ResourceID   string    `json:"resource_id"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SessionLog is one line of output from an agent session.
type SessionLog struct {
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
}

// Job is one SWE job bound to a repository.
type Job struct {
	ID        string    `json:"id"`
	RepoID    int64     `json:"repo_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TaskList is one page of agent tasks.
type TaskList struct {
	TotalCount int64   `json:"total_count"`
	Tasks      []*Task `json:"tasks"`
}

// SessionList is one page of agent sessions.
type SessionList struct {
	TotalCount int64      `json:"total_count"`
	Sessions   []*Session `json:"sessions"`
}
