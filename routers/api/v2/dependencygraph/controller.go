// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package dependencygraph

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

// TODO: the createRepositorySnapshot route still uses the shared echo fallback
// until its controller is added.

func diffRange(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.DiffRange(req.Context(), owner, repo, pathParam(req, "basehead"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func exportSbom(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ExportSBOM(req.Context(), owner, repo)
	writeServiceResult(w, value, err)
}

func fetchSbomReport(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.FetchSBOMReport(req.Context(), owner, repo, pathParam(req, "sbom_uuid"))
	writeServiceResult(w, value, err)
}

func generateSbomReport(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GenerateSBOMReport(req.Context(), owner, repo)
	writeServiceResult(w, value, err)
}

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
