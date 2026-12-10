// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package emojis

// TODO: the emojis group has no database tables. Its catalogue is loaded from
// modules/emoji and setting.UI, so this file only holds the response DTOs.

// Emoji is a single entry of the read-only emoji catalogue.
type Emoji struct {
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
}

// EmojiList is the paginated response of GET /emojis.
type EmojiList struct {
	Emojis []*Emoji `json:"emojis"`
}
