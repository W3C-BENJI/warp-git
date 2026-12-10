// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package copilot

import "time"

// TODO: the copilot API group has no physical Gitea tables, so this file holds
// the GitHub-compatible payloads instead of GORM models. Port models with
// primaryKey/index tags and TableName methods here if Copilot state is persisted.

// OrganizationDetails is the billing summary of an organization.
type OrganizationDetails struct {
	SeatBreakdown         *SeatBreakdown `json:"seat_breakdown"`
	PublicCodeSuggestions string         `json:"public_code_suggestions"`
	IdeChat               string         `json:"ide_chat"`
	PlatformChat          string         `json:"platform_chat"`
	Cli                   string         `json:"cli"`
	SeatManagementSetting string         `json:"seat_management_setting"`
	PlanType              string         `json:"plan_type"`
}

// SeatBreakdown counts the seats of an organization.
type SeatBreakdown struct {
	Total               int `json:"total"`
	AddedThisCycle      int `json:"added_this_cycle"`
	PendingCancellation int `json:"pending_cancellation"`
	PendingInvitation   int `json:"pending_invitation"`
	ActiveThisCycle     int `json:"active_this_cycle"`
	InactiveThisCycle   int `json:"inactive_this_cycle"`
}

// Seats is one page of Copilot seats.
type Seats struct {
	TotalSeats int     `json:"total_seats"`
	Seats      []*Seat `json:"seats"`
}

// Seat is a Copilot seat assigned to a user.
type Seat struct {
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`
	PendingCancellationDate *time.Time `json:"pending_cancellation_date,omitempty"`
	LastActivityAt          *time.Time `json:"last_activity_at,omitempty"`
	LastActivityEditor      string     `json:"last_activity_editor,omitempty"`
	PlanType                string     `json:"plan_type"`
	Assigner                *User      `json:"assigner,omitempty"`
	Assignee                *User      `json:"assignee,omitempty"`
}

// SeatDetails is the seat of a single organization member.
type SeatDetails struct {
	Assignee     *User                  `json:"assignee"`
	Organization *OrganizationReference `json:"organization"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	PlanType     string                 `json:"plan_type"`
}

// User is the user reference embedded in Copilot payloads.
type User struct {
	Login     string `json:"login"`
	ID        int64  `json:"id"`
	NodeID    string `json:"node_id,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
	Type      string `json:"type,omitempty"`
}

// OrganizationReference is the organization reference in seat payloads.
type OrganizationReference struct {
	Login string `json:"login"`
	ID    int64  `json:"id"`
}

// Metrics is one day of Copilot usage metrics.
type Metrics struct {
	Date               string              `json:"date"`
	TotalActiveUsers   int                 `json:"total_active_users"`
	TotalEngagedUsers  int                 `json:"total_engaged_users"`
	IdeCodeCompletions *IdeCodeCompletions `json:"copilot_ide_code_completions,omitempty"`
	IdeChat            *IdeChat            `json:"copilot_ide_chat,omitempty"`
}

// IdeCodeCompletions aggregates code completion usage.
type IdeCodeCompletions struct {
	TotalEngagedUsers int              `json:"total_engaged_users"`
	Languages         []*LanguageUsage `json:"languages,omitempty"`
	Editors           []*EditorUsage   `json:"editors,omitempty"`
}

// LanguageUsage is the usage of one programming language.
type LanguageUsage struct {
	Name              string `json:"name"`
	TotalEngagedUsers int    `json:"total_engaged_users"`
}

// EditorUsage is the usage of one editor.
type EditorUsage struct {
	Name              string `json:"name"`
	TotalEngagedUsers int    `json:"total_engaged_users"`
}

// IdeChat aggregates IDE chat usage.
type IdeChat struct {
	TotalEngagedUsers int `json:"total_engaged_users"`
}

// CloudAgentConfiguration is the cloud agent configuration of a repository.
type CloudAgentConfiguration struct {
	Enabled bool `json:"enabled"`
}

// CodeReviewSettings is the code review configuration of a repository.
type CodeReviewSettings struct {
	Enabled      bool `json:"enabled"`
	ReviewOnPush bool `json:"review_on_push"`
}
