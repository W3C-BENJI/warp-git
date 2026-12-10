// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package gists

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

func listGists(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListGists(req.Context(), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listPublicGists(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListPublicGists(req.Context(), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listStarredGists(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListStarredGists(req.Context(), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getGist(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetGist(req.Context(), pathParam(req, "gist_id"))
	writeServiceResult(w, value, err)
}

func listGistComments(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListGistComments(req.Context(), pathParam(req, "gist_id"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getGistComment(w http.ResponseWriter, req *http.Request) {
	commentID, err := pathInt64(req, "comment_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetGistComment(req.Context(), pathParam(req, "gist_id"), commentID)
	writeServiceResult(w, value, err)
}

func listGistCommits(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListGistCommits(req.Context(), pathParam(req, "gist_id"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listGistsForUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListGistsForUser(req.Context(), pathParam(req, "username"), pageOptions(req))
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
