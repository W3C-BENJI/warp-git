// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codequality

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

// TODO: the updateSetup route still uses the shared echo fallback until its
// handler is added.

func listFindings(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.ListFindings(req.Context(), owner, repo, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getFinding(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	findingNumber, err := pathInt64(req, "finding_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetFinding(req.Context(), owner, repo, findingNumber)
	writeServiceResult(w, value, err)
}

func getSetup(w http.ResponseWriter, req *http.Request) {
	owner, repo := repoParams(req)
	value, err := service.GetSetup(req.Context(), owner, repo)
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
