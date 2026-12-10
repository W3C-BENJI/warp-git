// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package search

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"gitea.dev/routers/api/v2/shared"
)

const (
	defaultPageSize = 30
	maxPageSize     = 100
)

var service = NewService()

func searchCode(w http.ResponseWriter, req *http.Request) {
	value, err := service.SearchCode(req.Context(), keyword(req), pageOptions(req))
	writeServiceResult(w, value, err)
}

func searchCommits(w http.ResponseWriter, req *http.Request) {
	value, err := service.SearchCommits(req.Context(), keyword(req), pageOptions(req))
	writeServiceResult(w, value, err)
}

func searchIssues(w http.ResponseWriter, req *http.Request) {
	value, err := service.SearchIssues(req.Context(), keyword(req), pageOptions(req))
	writeServiceResult(w, value, err)
}

func searchLabels(w http.ResponseWriter, req *http.Request) {
	value, err := service.SearchLabels(req.Context(), keyword(req), pageOptions(req))
	writeServiceResult(w, value, err)
}

func searchRepositories(w http.ResponseWriter, req *http.Request) {
	value, err := service.SearchRepositories(req.Context(), keyword(req), pageOptions(req))
	writeServiceResult(w, value, err)
}

func searchTopics(w http.ResponseWriter, req *http.Request) {
	value, err := service.SearchTopics(req.Context(), keyword(req), pageOptions(req))
	writeServiceResult(w, value, err)
}

func searchUsers(w http.ResponseWriter, req *http.Request) {
	value, err := service.SearchUsers(req.Context(), keyword(req), pageOptions(req))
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

func keyword(req *http.Request) string {
	return strings.TrimSpace(req.URL.Query().Get("q"))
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
