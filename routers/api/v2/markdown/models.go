// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package markdown

// TODO: the markdown group has no database tables, so this file carries the
// request and response payloads instead of GORM models.

// Option is the request body for rendering a markdown document.
type Option struct {
	Text    string `json:"text"`
	Mode    string `json:"mode"`
	Context string `json:"context"`
	Wiki    bool   `json:"wiki,omitempty"`
}

// Render is a rendered markdown document.
type Render string
