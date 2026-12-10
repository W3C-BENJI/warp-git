// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package orgs

import (
	"errors"
	"net/http"
	"strconv"

	"gitea.dev/routers/api/v2/shared"

	"github.com/go-chi/chi/v5"
)

var service = NewService()

func listOrganizations(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListOrganizations(req.Context(), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getOrganization(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetOrganization(req.Context(), chi.URLParam(req, "org"))
	writeServiceResult(w, value, err)
}

func listMembers(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListMembers(req.Context(), chi.URLParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func checkMembershipForUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.CheckMembershipForUser(req.Context(), chi.URLParam(req, "org"), chi.URLParam(req, "username"))
	writeServiceResult(w, value, err)
}

func listPublicMembers(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListPublicMembers(req.Context(), chi.URLParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func checkPublicMembershipForUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.CheckPublicMembershipForUser(req.Context(), chi.URLParam(req, "org"), chi.URLParam(req, "username"))
	writeServiceResult(w, value, err)
}

func listOrganizationsForUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListOrganizationsForUser(req.Context(), chi.URLParam(req, "username"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listMyOrganizations(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListMyOrganizations(req.Context(), pageOptions(req))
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
