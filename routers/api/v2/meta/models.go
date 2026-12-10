// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package meta

// TODO: the meta group has no database tables. This file holds the response
// DTOs instead; port GORM models here with TableName methods if meta state is
// ever persisted.

// RootLinks is the link map returned by the API root endpoint.
type RootLinks map[string]string

// SSHKeyFingerprints maps a key algorithm to the server's public key fingerprint.
type SSHKeyFingerprints map[string]string

// Domains lists the hostnames served by the instance.
type Domains struct {
	Website  string   `json:"website,omitempty"`
	API      string   `json:"api,omitempty"`
	Git      string   `json:"git,omitempty"`
	Packages string   `json:"packages,omitempty"`
	Pages    string   `json:"pages,omitempty"`
	Actions  []string `json:"actions,omitempty"`
}

// Meta describes the instance configuration exposed by the meta endpoint.
type Meta struct {
	VerifiablePasswordAuthentication bool               `json:"verifiable_password_authentication"`
	SSHKeyFingerprints               SSHKeyFingerprints `json:"ssh_key_fingerprints,omitempty"`
	SSHKeys                          []string           `json:"ssh_keys,omitempty"`
	Hooks                            []string           `json:"hooks,omitempty"`
	Web                              []string           `json:"web,omitempty"`
	API                              []string           `json:"api,omitempty"`
	Git                              []string           `json:"git,omitempty"`
	Packages                         []string           `json:"packages,omitempty"`
	Pages                            []string           `json:"pages,omitempty"`
	Importer                         []string           `json:"importer,omitempty"`
	Actions                          []string           `json:"actions,omitempty"`
	Dependabot                       []string           `json:"dependabot,omitempty"`
	Domains                          Domains            `json:"domains"`
}

// APIVersion is one supported REST API version.
type APIVersion string

// APIVersions is the list of API versions supported by the instance.
type APIVersions []APIVersion

// Octocat holds the mascot saying returned by the octocat endpoint.
type Octocat struct {
	Octocat string `json:"octocat"`
}

// Zen holds the saying returned by the zen endpoint.
type Zen struct {
	Zen string `json:"zen"`
}
