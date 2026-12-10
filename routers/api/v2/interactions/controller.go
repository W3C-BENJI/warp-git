// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package interactions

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

// TODO: the remaining routes in Routes still use the shared echo fallback until
// their controller functions are added.

func getRestrictionsForOrg(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetRestrictionsForOrg(req.Context(), chi.URLParam(req, "org"))
	writeServiceResult(w, value, err)
}

func getPullRequestCreationCapForOrg(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetPullRequestCreationCapForOrg(req.Context(), chi.URLParam(req, "org"))
	writeServiceResult(w, value, err)
}

func getRestrictionsForRepo(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetRestrictionsForRepo(req.Context(), owner, repo)
	writeServiceResult(w, value, err)
}

func getPullRequestBypassListForRepo(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetPullRequestBypassListForRepo(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getPullRequestCreationCapForRepo(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetPullRequestCreationCapForRepo(req.Context(), owner, repo)
	writeServiceResult(w, value, err)
}

func getRestrictionsForAuthenticatedUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetRestrictionsForAuthenticatedUser(req.Context())
	writeServiceResult(w, value, err)
}

func writeError(w http.ResponseWriter, status int, message string) {
	shared.WriteJSON(w, status, map[string]string{"message": message})
}

// writeServiceResult renders a service response.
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
