// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package reactions

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"gitea.dev/routers/api/v2/shared"

	"github.com/go-chi/chi/v5"
)

const (
	defaultPageSize = 30
	maxPageSize     = 100
)

var service = NewService()

// TODO: the remaining routes in Routes still use the shared echo fallback
// until their create and delete controller functions are added.

func listTeamDiscussionCommentReactions(w http.ResponseWriter, req *http.Request) {
	discussionNumber, err := pathInt64(req, "discussion_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	commentNumber, err := pathInt64(req, "comment_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListTeamDiscussionCommentReactions(req.Context(), pathParam(req, "org"), pathParam(req, "team_slug"), discussionNumber, commentNumber, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listTeamDiscussionReactions(w http.ResponseWriter, req *http.Request) {
	discussionNumber, err := pathInt64(req, "discussion_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListTeamDiscussionReactions(req.Context(), pathParam(req, "org"), pathParam(req, "team_slug"), discussionNumber, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listCommitCommentReactions(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	commentID, err := pathInt64(req, "comment_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListCommitCommentReactions(req.Context(), owner, repo, commentID, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listIssueCommentReactions(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	commentID, err := pathInt64(req, "comment_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListIssueCommentReactions(req.Context(), owner, repo, commentID, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listIssueReactions(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	issueNumber, err := pathInt64(req, "issue_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListIssueReactions(req.Context(), owner, repo, issueNumber, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listPullRequestReviewCommentReactions(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	commentID, err := pathInt64(req, "comment_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListPullRequestReviewCommentReactions(req.Context(), owner, repo, commentID, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listReleaseReactions(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	releaseID, err := pathInt64(req, "release_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListReleaseReactions(req.Context(), owner, repo, releaseID, pageOptions(req))
	writeServiceResult(w, value, err)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	shared.WriteJSON(w, status, value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"message": message})
}

func writeNotImplemented(w http.ResponseWriter) {
	writeError(w, http.StatusNotImplemented, "endpoint not implemented")
}

// writeServiceResult renders a service response. TODO: map domain errors to
// 403/404 like the v1 API instead of falling back to 500.
func writeServiceResult(w http.ResponseWriter, value any, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, value)
	case errors.Is(err, ErrNotImplemented):
		writeNotImplemented(w)
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func repoParams(req *http.Request) (owner, repo string) {
	return chi.URLParam(req, "owner"), chi.URLParam(req, "repo")
}

func pathParam(req *http.Request, name string) string {
	return chi.URLParam(req, name)
}

func pathInt64(req *http.Request, name string) (int64, error) {
	raw := pathParam(req, name)
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("pathInt64: invalid %s %q", name, raw)
	}
	return value, nil
}

func pageOptions(req *http.Request) ListOptions {
	query := req.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	perPage, _ := strconv.Atoi(query.Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = defaultPageSize
	}
	if perPage > maxPageSize {
		perPage = maxPageSize
	}
	return ListOptions{Page: page, PerPage: perPage}
}
