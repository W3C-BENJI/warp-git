// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package gists

import "time"

// TODO: gists have no persistence layer in this codebase yet, so this file
// holds the GitHub-compatible request/response DTOs instead of GORM models.
// Add the gist, gist_revision, gist_comment and gist_star tables with their
// TableName methods once the endpoints get a storage implementation.

// Gist is the GitHub-compatible gist payload.
type Gist struct {
	ID          string               `json:"id"`
	Description string               `json:"description"`
	Public      bool                 `json:"public"`
	Owner       *GistUser            `json:"owner,omitempty"`
	Files       map[string]*GistFile `json:"files"`
	Comments    int                  `json:"comments"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

// GistFile is one file of a gist.
type GistFile struct {
	Filename  string `json:"filename"`
	Type      string `json:"type"`
	Language  string `json:"language"`
	RawURL    string `json:"raw_url"`
	Size      int64  `json:"size"`
	Truncated bool   `json:"truncated"`
	Content   string `json:"content,omitempty"`
}

// GistUser is the owner or commenter of a gist.
type GistUser struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"`
	FullName  string `json:"full_name"`
	AvatarURL string `json:"avatar_url"`
}

// GistComment is a comment on a gist.
type GistComment struct {
	ID        int64     `json:"id"`
	Body      string    `json:"body"`
	User      *GistUser `json:"user,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GistChangeStatus summarizes the line changes of a gist revision.
type GistChangeStatus struct {
	Deletions int `json:"deletions"`
	Additions int `json:"additions"`
	Total     int `json:"total"`
}

// GistCommit is one revision of a gist.
type GistCommit struct {
	URL          string            `json:"url"`
	Version      string            `json:"version"`
	User         *GistUser         `json:"user,omitempty"`
	ChangeStatus *GistChangeStatus `json:"change_status"`
	CommittedAt  time.Time         `json:"committed_at"`
}

// TODO: add the create, update and comment request DTOs together with the
// POST, PATCH and DELETE handlers.
