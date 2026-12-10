// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package agentautomations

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

// TODO: the remaining routes in Routes still use the shared echo fallback
// until their controller functions are added.

func listAutomations(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListAutomations(req.Context(), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listRepoAutomationTags(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListRepoAutomationTags(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getRepoAutomationTag(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	tagID, err := pathInt64(req, "tag_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetRepoAutomationTag(req.Context(), owner, repo, tagID)
	writeServiceResult(w, value, err)
}

func listRepoAutomations(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListRepoAutomations(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getRepoAutomation(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	automationID, err := pathInt64(req, "automation_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetRepoAutomation(req.Context(), owner, repo, automationID)
	writeServiceResult(w, value, err)
}

func listAutomationRevisions(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	automationID, err := pathInt64(req, "automation_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListAutomationRevisions(req.Context(), owner, repo, automationID, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getAutomationRevision(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	automationID, err := pathInt64(req, "automation_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	revisionID, err := pathInt64(req, "revision_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetAutomationRevision(req.Context(), owner, repo, automationID, revisionID)
	writeServiceResult(w, value, err)
}

func listRepoAutomationTasks(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	automationID, err := pathInt64(req, "automation_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListRepoAutomationTasks(req.Context(), owner, repo, automationID, pageOptions(req))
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
