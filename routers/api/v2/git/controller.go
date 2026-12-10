// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package git

import (
	"errors"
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

// TODO: these handlers are the first slice of the git API. The remaining
// routes in Routes still use the shared echo fallback until their controller
// functions are added.

func getBlob(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetBlob(req.Context(), owner, repo, pathParam(req, "file_sha"))
	writeServiceResult(w, value, err)
}

func getCommit(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetCommit(req.Context(), owner, repo, pathParam(req, "commit_sha"))
	writeServiceResult(w, value, err)
}

func listMatchingRefs(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListMatchingRefs(req.Context(), owner, repo, pathParam(req, "ref"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getRef(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetRef(req.Context(), owner, repo, pathParam(req, "ref"))
	writeServiceResult(w, value, err)
}

func getTag(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetAnnotatedTag(req.Context(), owner, repo, pathParam(req, "tag_sha"))
	writeServiceResult(w, value, err)
}

func getTree(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	recursive, _ := strconv.ParseBool(req.URL.Query().Get("recursive"))
	value, err := service.GetTree(req.Context(), owner, repo, pathParam(req, "tree_sha"), recursive, pageOptions(req))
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
// 400/404 like the v1 API instead of falling back to 500.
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
