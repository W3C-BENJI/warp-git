// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package secretscanning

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

// TODO: these handlers are the first slice of the secretscanning API. The
// remaining routes in Routes still use the shared echo fallback until their
// controller functions are added.

func listOrgAlerts(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListOrgAlerts(req.Context(), pathParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listOrgCustomPatterns(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListOrgCustomPatterns(req.Context(), pathParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getOrgDryRun(w http.ResponseWriter, req *http.Request) {
	dryRunID, err := pathInt64(req, "dry_run_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetOrgDryRun(req.Context(), pathParam(req, "org"), dryRunID)
	writeServiceResult(w, value, err)
}

func listRepoAlerts(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListRepoAlerts(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getAlert(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	alertNumber, err := pathInt64(req, "alert_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetAlert(req.Context(), owner, repo, alertNumber)
	writeServiceResult(w, value, err)
}

func listAlertLocations(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	alertNumber, err := pathInt64(req, "alert_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListAlertLocations(req.Context(), owner, repo, alertNumber, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listRepoCustomPatterns(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListRepoCustomPatterns(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getRepoDryRun(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	dryRunID, err := pathInt64(req, "dry_run_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetRepoDryRun(req.Context(), owner, repo, dryRunID)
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
