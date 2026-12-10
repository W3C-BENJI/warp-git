// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issues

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

func listIssues(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListIssues(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getIssue(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	number, err := pathInt64(req, "issue_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetIssue(req.Context(), owner, repo, number)
	writeServiceResult(w, value, err)
}

func listComments(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	number, err := pathInt64(req, "issue_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListComments(req.Context(), owner, repo, number, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listCommentsForRepo(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListCommentsForRepo(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func listLabels(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListLabels(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getLabel(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetLabel(req.Context(), owner, repo, pathParam(req, "name"))
	writeServiceResult(w, value, err)
}

func listMilestones(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListMilestones(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getMilestone(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	number, err := pathInt64(req, "milestone_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetMilestone(req.Context(), owner, repo, number)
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
		return 0, fmt.Errorf("invalid %s %q", name, raw)
	}
	return value, nil
}

func pageOptions(req *http.Request) ListOptions {
	query := req.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	perPage, _ := strconv.Atoi(query.Get("per_page"))
	return ListOptions{Page: page, PerPage: perPage}.withDefaults()
}
