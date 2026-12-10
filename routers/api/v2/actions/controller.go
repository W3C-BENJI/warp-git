// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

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

// TODO: these handlers are the first slice of the actions API. The remaining
// routes in Routes still use the shared echo fallback until their controller
// functions are added.

func listWorkflowRuns(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListWorkflowRuns(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getWorkflowRun(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	runID, err := pathInt64(req, "run_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetWorkflowRun(req.Context(), owner, repo, runID)
	writeServiceResult(w, value, err)
}

func listJobsForWorkflowRun(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	runID, err := pathInt64(req, "run_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListJobsForWorkflowRun(req.Context(), owner, repo, runID, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getJob(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	jobID, err := pathInt64(req, "job_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetJob(req.Context(), owner, repo, jobID)
	writeServiceResult(w, value, err)
}

func listArtifacts(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListArtifacts(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getArtifact(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	artifactID, err := pathInt64(req, "artifact_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetArtifact(req.Context(), owner, repo, artifactID)
	writeServiceResult(w, value, err)
}

func listWorkflows(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListWorkflows(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listRunners(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListRunners(req.Context(), owner, repo, pageOptions(req))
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
