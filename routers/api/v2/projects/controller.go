// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package projects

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

func listProjectsForOrg(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListProjectsForOrg(req.Context(), pathParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listProjectsForRepo(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListProjectsForRepo(req.Context(), pathParam(req, "owner"), pathParam(req, "repo"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listProjectsForUser(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListProjectsForUser(req.Context(), pathParam(req, "username"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getProject(w http.ResponseWriter, req *http.Request) {
	projectID, err := pathInt64(req, "project_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetProject(req.Context(), projectID)
	writeServiceResult(w, value, err)
}

func listProjectColumns(w http.ResponseWriter, req *http.Request) {
	projectID, err := pathInt64(req, "project_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListProjectColumns(req.Context(), projectID, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getProjectColumn(w http.ResponseWriter, req *http.Request) {
	columnID, err := pathInt64(req, "column_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetProjectColumn(req.Context(), columnID)
	writeServiceResult(w, value, err)
}

func listProjectCards(w http.ResponseWriter, req *http.Request) {
	columnID, err := pathInt64(req, "column_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListProjectCards(req.Context(), columnID, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getProjectCard(w http.ResponseWriter, req *http.Request) {
	cardID, err := pathInt64(req, "card_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetProjectCard(req.Context(), cardID)
	writeServiceResult(w, value, err)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	shared.WriteJSON(w, status, value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"message": message})
}

// writeServiceResult renders a service response, mapping ErrNotImplemented to 501.
func writeServiceResult(w http.ResponseWriter, value any, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, value)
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
