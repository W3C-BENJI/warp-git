// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package agents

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

// TODO: these handlers are the first slice of the agents API. The remaining
// routes in Routes still use the shared echo fallback until their controller
// functions are added.

func listOrgSecrets(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListOrgSecrets(req.Context(), chi.URLParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getOrgPublicKey(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetOrgPublicKey(req.Context(), chi.URLParam(req, "org"))
	writeServiceResult(w, value, err)
}

func listOrgVariables(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListOrgVariables(req.Context(), chi.URLParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getOrgVariable(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetOrgVariable(req.Context(), chi.URLParam(req, "org"), chi.URLParam(req, "name"))
	writeServiceResult(w, value, err)
}

func listRepoSecrets(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListRepoSecrets(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getRepoPublicKey(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetRepoPublicKey(req.Context(), owner, repo)
	writeServiceResult(w, value, err)
}

func listRepoVariables(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListRepoVariables(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getRepoVariable(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetRepoVariable(req.Context(), owner, repo, chi.URLParam(req, "name"))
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
