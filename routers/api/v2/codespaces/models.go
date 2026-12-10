// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codespaces

import "time"

// TODO: codespaces has no persistence in Gitea yet, so this file holds the
// GitHub-compatible payloads instead of GORM models. Replace these with real
// models and TableName methods once a storage backend exists.

// Codespace is a single GitHub-compatible codespace.
type Codespace struct {
	ID          int64                `json:"id"`
	Name        string               `json:"name"`
	DisplayName string               `json:"display_name,omitempty"`
	State       string               `json:"state"`
	Owner       *CodespaceOwner      `json:"owner,omitempty"`
	Repository  *CodespaceRepository `json:"repository,omitempty"`
	Machine     *CodespaceMachine    `json:"machine,omitempty"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
	LastUsedAt  time.Time            `json:"last_used_at"`
}

// CodespaceOwner is the user a codespace belongs to.
type CodespaceOwner struct {
	Login string `json:"login"`
}

// CodespaceRepository is the repository a codespace was created from.
type CodespaceRepository struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Private  bool   `json:"private"`
}

// CodespaceMachine describes the machine backing a codespace.
type CodespaceMachine struct {
	Name            string `json:"name"`
	DisplayName     string `json:"display_name"`
	OperatingSystem string `json:"operating_system"`
	StorageInBytes  int64  `json:"storage_in_bytes"`
	MemoryInBytes   int64  `json:"memory_in_bytes"`
	CPUs            int    `json:"cpus"`
}

// CodespaceSecret is a codespace secret without its value.
type CodespaceSecret struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// CodespacePublicKey is the public key used to encrypt a secret.
type CodespacePublicKey struct {
	KeyID string `json:"key_id"`
	Key   string `json:"key"`
}

// CodespaceAccessSelection is the request payload for organization access rules.
type CodespaceAccessSelection struct {
	AccessType        string   `json:"access_type,omitempty"`
	SelectedUserIDs   []int64  `json:"selected_user_ids,omitempty"`
	SelectedUsernames []string `json:"selected_usernames,omitempty"`
}

// CodespaceExportDetails is the state of a codespace export.
type CodespaceExportDetails struct {
	ID          int64      `json:"id"`
	State       string     `json:"state"`
	Branch      string     `json:"branch"`
	Sha         string     `json:"sha"`
	ExportURL   string     `json:"export_url"`
	HTMLURL     string     `json:"html_url"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}
