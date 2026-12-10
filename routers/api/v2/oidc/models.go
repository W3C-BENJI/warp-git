// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package oidc

// TODO: the oidc group has no database tables. Organization OIDC customization
// still lacks a storage location, so this file only holds the response DTOs.

// CustomPropertyInclusion is a repository custom property included in the
// OIDC token for an organization.
type CustomPropertyInclusion struct {
	PropertyName string `json:"property_name"`
}

// CustomSubTemplate is an organization's customization template for the
// OIDC subject claim.
type CustomSubTemplate struct {
	IncludeClaimKeys    []string `json:"include_claim_keys"`
	UseImmutableSubject bool     `json:"use_immutable_subject,omitempty"`
}
