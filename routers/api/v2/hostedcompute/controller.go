// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hostedcompute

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

func listNetworkConfigurationsForOrg(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListNetworkConfigurationsForOrg(req.Context(), chi.URLParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getNetworkConfigurationForOrg(w http.ResponseWriter, req *http.Request) {
	configID, err := pathNumericID(req, "network_configuration_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetNetworkConfigurationForOrg(req.Context(), chi.URLParam(req, "org"), configID)
	writeServiceResult(w, value, err)
}

func getNetworkSettingsForOrg(w http.ResponseWriter, req *http.Request) {
	settingsID, err := pathNumericID(req, "network_settings_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetNetworkSettingsForOrg(req.Context(), chi.URLParam(req, "org"), settingsID)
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

func pathNumericID(req *http.Request, name string) (string, error) {
	raw := chi.URLParam(req, name)
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return "", fmt.Errorf("pathNumericID: invalid %s %q", name, raw)
	}
	return raw, nil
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
