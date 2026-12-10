// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package copilotspaces

import (
	"encoding/json" //nolint:depguard // RawMessage has no alias in modules/json
	"time"

	"gitea.dev/modules/structs"
)

// TODO: Copilot spaces have no tables in models/ yet, so this file holds the
// GitHub-compatible DTOs instead of GORM models. Add the copilot_space,
// copilot_space_resource and copilot_space_collaborator models with TableName()
// plus the create, update and collaborator DTOs when the storage layer lands.

// CopilotSpace is the API representation of a Copilot space.
type CopilotSpace struct {
	ID          int64         `json:"id"`
	Number      int64         `json:"number"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Owner       *structs.User `json:"owner"`
	Creator     *structs.User `json:"creator"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	HTMLURL     string        `json:"html_url"`
	APIURL      string        `json:"api_url"`
}

// CopilotSpaceList is the response envelope for Copilot space list endpoints.
type CopilotSpaceList struct {
	Spaces []*CopilotSpace `json:"spaces"`
}

// CopilotSpaceResource is the API representation of a resource attached to a Copilot space.
type CopilotSpaceResource struct {
	ID                      int64           `json:"id"`
	ResourceType            string          `json:"resource_type"`
	CopilotChatAttachmentID *int64          `json:"copilot_chat_attachment_id"`
	Metadata                json.RawMessage `json:"metadata"`
	CreatedAt               time.Time       `json:"created_at"`
	UpdatedAt               time.Time       `json:"updated_at"`
}

// CopilotSpaceResourceList is the response envelope for Copilot space resource list endpoints.
type CopilotSpaceResourceList struct {
	Resources []*CopilotSpaceResource `json:"resources"`
}
