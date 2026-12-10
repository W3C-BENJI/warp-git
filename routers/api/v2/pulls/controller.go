// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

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

func writeError(w http.ResponseWriter, status int, message string) {
	shared.WriteJSON(w, status, map[string]string{"message": message})
}

// writeServiceResult renders a service response. TODO: map domain errors to
// 403/404 like the v1 API instead of falling back to 500.
func writeServiceResult(w http.ResponseWriter, value any, err error) {
	switch {
	case err == nil:
		shared.WriteJSON(w, http.StatusOK, value)
	case errors.Is(err, ErrNotImplemented):
		writeError(w, http.StatusNotImplemented, "endpoint not implemented")
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func repoParams(req *http.Request) (owner, repo string) {
	return chi.URLParam(req, "owner"), chi.URLParam(req, "repo")
}

func pathInt64(req *http.Request, name string) (int64, error) {
	raw := chi.URLParam(req, name)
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

func pullParams(req *http.Request) (owner, repo string, pullNumber int64, err error) {
	owner, repo = repoParams(req)
	pullNumber, err = pathInt64(req, "pull_number")
	return owner, repo, pullNumber, err
}

func listPullRequests(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListPullRequests(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getPullRequest(w http.ResponseWriter, req *http.Request) {
	owner, repo, pullNumber, err := pullParams(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetPullRequest(req.Context(), owner, repo, pullNumber)
	writeServiceResult(w, value, err)
}

func listReviews(w http.ResponseWriter, req *http.Request) {
	owner, repo, pullNumber, err := pullParams(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListReviews(req.Context(), owner, repo, pullNumber, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listReviewComments(w http.ResponseWriter, req *http.Request) {
	owner, repo, pullNumber, err := pullParams(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListReviewComments(req.Context(), owner, repo, pullNumber, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listCommits(w http.ResponseWriter, req *http.Request) {
	owner, repo, pullNumber, err := pullParams(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListCommits(req.Context(), owner, repo, pullNumber, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listFiles(w http.ResponseWriter, req *http.Request) {
	owner, repo, pullNumber, err := pullParams(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListFiles(req.Context(), owner, repo, pullNumber, pageOptions(req))
	writeServiceResult(w, value, err)
}
