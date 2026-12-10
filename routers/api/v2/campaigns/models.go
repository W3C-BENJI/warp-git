// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package campaigns

import "time"

// TODO: campaigns have no GORM model or table under models/ yet, so this file
// holds the GitHub-compatible payloads only. Port the campaign table and its
// query helpers here once the store and migrations exist.

const (
	CampaignStateOpen   = "open"
	CampaignStateClosed = "closed"
)

// Campaign is a security campaign of an organization.
type Campaign struct {
	Number             int64              `json:"number"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
	Name               string             `json:"name"`
	Description        string             `json:"description"`
	Managers           []CampaignManager  `json:"managers"`
	EndsAt             time.Time          `json:"ends_at"`
	ClosedAt           *time.Time         `json:"closed_at"`
	State              string             `json:"state"`
	ContactLink        string             `json:"contact_link,omitempty"`
	CodeScanningAlerts []CampaignAlertRef `json:"code_scanning_alerts,omitempty"`
}

// CampaignManager is a user responsible for a campaign.
type CampaignManager struct {
	Login string `json:"login"`
	ID    int64  `json:"id"`
}

// CampaignAlertRef selects the alerts of one git reference for a campaign.
type CampaignAlertRef struct {
	Ref   string `json:"ref"`
	State string `json:"state"`
}

// CreateCampaignRequest is the body of POST /orgs/{org}/campaigns.
type CreateCampaignRequest struct {
	Name               string             `json:"name"`
	Description        string             `json:"description"`
	Managers           []string           `json:"managers"`
	TeamManagers       []string           `json:"team_managers"`
	EndsAt             time.Time          `json:"ends_at"`
	ContactLink        string             `json:"contact_link"`
	CodeScanningAlerts []CampaignAlertRef `json:"code_scanning_alerts"`
	GenerateIssues     bool               `json:"generate_issues"`
}

// UpdateCampaignRequest is the body of PATCH /orgs/{org}/campaigns/{campaign_number}.
type UpdateCampaignRequest struct {
	Name               *string             `json:"name"`
	Description        *string             `json:"description"`
	Managers           []string            `json:"managers"`
	TeamManagers       []string            `json:"team_managers"`
	EndsAt             *time.Time          `json:"ends_at"`
	ContactLink        *string             `json:"contact_link"`
	CodeScanningAlerts *[]CampaignAlertRef `json:"code_scanning_alerts"`
	GenerateIssues     *bool               `json:"generate_issues"`
	State              *string             `json:"state"`
}
