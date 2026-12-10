// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package codesecurity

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

func listConfigurationsForOrg(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListConfigurationsForOrg(req.Context(), chi.URLParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getDefaultConfigurations(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetDefaultConfigurations(req.Context(), chi.URLParam(req, "org"))
	writeServiceResult(w, value, err)
}

func getConfiguration(w http.ResponseWriter, req *http.Request) {
	configurationID, err := pathInt64(req, "configuration_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetConfiguration(req.Context(), chi.URLParam(req, "org"), configurationID)
	writeServiceResult(w, value, err)
}

func listRepositoriesForConfiguration(w http.ResponseWriter, req *http.Request) {
	configurationID, err := pathInt64(req, "configuration_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListRepositoriesForConfiguration(req.Context(), chi.URLParam(req, "org"), configurationID, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getConfigurationForRepository(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetConfigurationForRepository(req.Context(), chi.URLParam(req, "owner"), chi.URLParam(req, "repo"))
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
