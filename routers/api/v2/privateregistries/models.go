// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package privateregistries

import "time"

// TODO: privateregistries has no Gitea tables yet, so this package only holds
// the request/response DTOs. Add the registry configuration and encrypted
// secret models here with TableName methods once persistence is introduced.

// PrivateRegistry is one organization private registry configuration, without
// its encrypted value.
type PrivateRegistry struct {
	Name         string    `json:"name"`
	RegistryType string    `json:"registry_type"`
	URL          string    `json:"url,omitempty"`
	Username     string    `json:"username,omitempty"`
	AuthType     string    `json:"auth_type,omitempty"`
	ReplacesBase bool      `json:"replaces_base"`
	Visibility   string    `json:"visibility"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// PrivateRegistryList is the response of GET /orgs/{org}/private-registries.
type PrivateRegistryList struct {
	TotalCount     int                `json:"total_count"`
	Configurations []*PrivateRegistry `json:"configurations"`
}

// PrivateRegistryPublicKey is the key used to encrypt a registry secret.
type PrivateRegistryPublicKey struct {
	KeyID string `json:"key_id"`
	Key   string `json:"key"`
}

// CreatePrivateRegistryRequest is the body of POST /orgs/{org}/private-registries.
type CreatePrivateRegistryRequest struct {
	Name                  string  `json:"name"`
	RegistryType          string  `json:"registry_type"`
	URL                   string  `json:"url"`
	Username              string  `json:"username,omitempty"`
	EncryptedValue        string  `json:"encrypted_value,omitempty"`
	KeyID                 string  `json:"key_id,omitempty"`
	AuthType              string  `json:"auth_type,omitempty"`
	ReplacesBase          bool    `json:"replaces_base,omitempty"`
	Visibility            string  `json:"visibility"`
	SelectedRepositoryIDs []int64 `json:"selected_repository_ids,omitempty"`
}

// UpdatePrivateRegistryRequest is the body of PATCH /orgs/{org}/private-registries/{secret_name}.
type UpdatePrivateRegistryRequest struct {
	RegistryType          string  `json:"registry_type,omitempty"`
	URL                   string  `json:"url,omitempty"`
	Username              string  `json:"username,omitempty"`
	EncryptedValue        string  `json:"encrypted_value,omitempty"`
	KeyID                 string  `json:"key_id,omitempty"`
	AuthType              string  `json:"auth_type,omitempty"`
	ReplacesBase          bool    `json:"replaces_base,omitempty"`
	Visibility            string  `json:"visibility,omitempty"`
	SelectedRepositoryIDs []int64 `json:"selected_repository_ids,omitempty"`
}
