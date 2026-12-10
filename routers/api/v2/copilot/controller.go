// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package copilot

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

// TODO: the remaining routes in Routes keep using the shared echo fallback
// until their controller functions are added.

func getOrganizationDetails(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetOrganizationDetails(req.Context(), pathParam(req, "org"))
	writeServiceResult(w, value, err)
}

func listSeats(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListSeats(req.Context(), pathParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getSeatDetailsForUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetSeatDetailsForUser(req.Context(), pathParam(req, "org"), pathParam(req, "username"))
	writeServiceResult(w, value, err)
}

func organizationMetrics(w http.ResponseWriter, req *http.Request) {
	value, err := service.OrganizationMetrics(req.Context(), pathParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func organizationUsage(w http.ResponseWriter, req *http.Request) {
	value, err := service.OrganizationUsage(req.Context(), pathParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func teamMetrics(w http.ResponseWriter, req *http.Request) {
	value, err := service.TeamMetrics(req.Context(), pathParam(req, "org"), pathParam(req, "team_slug"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getCloudAgentConfiguration(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetCloudAgentConfiguration(req.Context(), owner, repo)
	writeServiceResult(w, value, err)
}

func getRepositoryCodeReviewSettings(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetRepositoryCodeReviewSettings(req.Context(), owner, repo)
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

// writeServiceResult renders a service response.
// TODO: map domain errors to 403/404 like the v1 API instead of falling back to 500.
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
