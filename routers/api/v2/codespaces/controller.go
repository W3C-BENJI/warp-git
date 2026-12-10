// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codespaces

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

func listInOrganization(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListInOrganization(req.Context(), chi.URLParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listOrgSecrets(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListOrgSecrets(req.Context(), chi.URLParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getCodespacesForUserInOrg(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetCodespacesForUserInOrg(req.Context(), chi.URLParam(req, "org"), chi.URLParam(req, "username"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listInRepositoryForAuthenticatedUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListInRepositoryForAuthenticatedUser(req.Context(), chi.URLParam(req, "owner"), chi.URLParam(req, "repo"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listDevcontainersInRepositoryForAuthenticatedUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListDevcontainersInRepositoryForAuthenticatedUser(req.Context(), chi.URLParam(req, "owner"), chi.URLParam(req, "repo"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func repoMachinesForAuthenticatedUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.RepoMachinesForAuthenticatedUser(req.Context(), chi.URLParam(req, "owner"), chi.URLParam(req, "repo"))
	writeServiceResult(w, value, err)
}

func listForAuthenticatedUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListForAuthenticatedUser(req.Context(), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getForAuthenticatedUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetForAuthenticatedUser(req.Context(), chi.URLParam(req, "codespace_name"))
	writeServiceResult(w, value, err)
}

func writeError(w http.ResponseWriter, status int, message string) {
	shared.WriteJSON(w, status, map[string]string{"message": message})
}

// TODO: map domain errors to 403/404 like the v1 API instead of falling back to 500.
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
