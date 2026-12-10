// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package git

// TODO: the git group has no database tables. Its endpoints read and write Git
// objects through modules/git and services/repository/files, so this file only
// holds the GitHub-compatible response DTOs. Add the create/update request DTOs
// once those routes leave the shared echo fallback.

// Object identifies one Git object.
type Object struct {
	Type string `json:"type"`
	SHA  string `json:"sha"`
	URL  string `json:"url"`
}

// Reference is a Git ref and the object it points to.
type Reference struct {
	Ref    string  `json:"ref"`
	URL    string  `json:"url"`
	Object *Object `json:"object"`
}

// Blob is the payload of GET /repos/{owner}/{repo}/git/blobs/{file_sha}.
type Blob struct {
	Content  *string `json:"content"`
	Encoding *string `json:"encoding"`
	URL      string  `json:"url"`
	SHA      string  `json:"sha"`
	Size     int64   `json:"size"`
	LfsOid   *string `json:"lfs_oid,omitempty"`
	LfsSize  *int64  `json:"lfs_size,omitempty"`
}

// TreeEntry is one file or directory of a Git tree.
type TreeEntry struct {
	Path string `json:"path"`
	Mode string `json:"mode"`
	Type string `json:"type"`
	Size int64  `json:"size"`
	SHA  string `json:"sha"`
	URL  string `json:"url"`
}

// Tree is the payload of GET /repos/{owner}/{repo}/git/trees/{tree_sha}.
type Tree struct {
	SHA        string       `json:"sha"`
	URL        string       `json:"url"`
	Entries    []*TreeEntry `json:"tree"`
	Truncated  bool         `json:"truncated"`
	Page       int          `json:"page"`
	TotalCount int          `json:"total_count"`
}

// CommitIdentity is an author or committer of a Git commit.
type CommitIdentity struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Date  string `json:"date"`
}

// Commit is the payload of GET /repos/{owner}/{repo}/git/commits/{commit_sha}.
type Commit struct {
	URL       string          `json:"url"`
	SHA       string          `json:"sha"`
	Message   string          `json:"message"`
	Author    *CommitIdentity `json:"author"`
	Committer *CommitIdentity `json:"committer"`
	Tree      *Object         `json:"tree"`
	Parents   []*Object       `json:"parents"`
}

// AnnotatedTag is the payload of GET /repos/{owner}/{repo}/git/tags/{tag_sha}.
type AnnotatedTag struct {
	Tag     string          `json:"tag"`
	SHA     string          `json:"sha"`
	URL     string          `json:"url"`
	Message string          `json:"message"`
	Tagger  *CommitIdentity `json:"tagger"`
	Object  *Object         `json:"object"`
}
