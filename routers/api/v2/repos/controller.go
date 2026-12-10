// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repos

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

// TODO: these handlers are the first slice of the repos API. The remaining
// routes in Routes still use the shared echo fallback until their controller
// functions are added.

func listOrgRepositories(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListOrgRepositories(req.Context(), pathParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getRepository(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetRepository(req.Context(), owner, repo)
	writeServiceResult(w, value, err)
}

func listBranches(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListBranches(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getBranch(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetBranch(req.Context(), owner, repo, pathParam(req, "branch"))
	writeServiceResult(w, value, err)
}

func listTags(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListTags(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listReleases(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListReleases(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getRelease(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	releaseID, err := pathInt64(req, "release_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetRelease(req.Context(), owner, repo, releaseID)
	writeServiceResult(w, value, err)
}

func listUserRepositories(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListUserRepositories(req.Context(), pathParam(req, "username"), pageOptions(req))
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
