// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codesofconduct

// TODO: codes of conduct are static GitHub-defined templates with no Gitea
// tables, so this package only defines the request/response DTOs. Add a
// CodeOfConductTemplate source and map it here once the endpoints are backed
// by real data.

// CodeOfConduct is the GitHub-compatible representation of a code of conduct.
type CodeOfConduct struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	URL     string `json:"url"`
	HTMLURL string `json:"html_url"`
	Body    string `json:"body,omitempty"`
}
