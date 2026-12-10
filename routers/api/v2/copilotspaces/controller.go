// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package copilotspaces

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

func listOrgSpaces(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListOrgSpaces(req.Context(), pathParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getOrgSpace(w http.ResponseWriter, req *http.Request) {
	spaceNumber, err := pathInt64(req, "space_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetOrgSpace(req.Context(), pathParam(req, "org"), spaceNumber)
	writeServiceResult(w, value, err)
}

func listOrgSpaceResources(w http.ResponseWriter, req *http.Request) {
	spaceNumber, err := pathInt64(req, "space_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListOrgSpaceResources(req.Context(), pathParam(req, "org"), spaceNumber, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getOrgSpaceResource(w http.ResponseWriter, req *http.Request) {
	spaceNumber, err := pathInt64(req, "space_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	resourceID, err := pathInt64(req, "space_resource_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetOrgSpaceResource(req.Context(), pathParam(req, "org"), spaceNumber, resourceID)
	writeServiceResult(w, value, err)
}

func listUserSpaces(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListUserSpaces(req.Context(), pathParam(req, "username"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getUserSpace(w http.ResponseWriter, req *http.Request) {
	spaceNumber, err := pathInt64(req, "space_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetUserSpace(req.Context(), pathParam(req, "username"), spaceNumber)
	writeServiceResult(w, value, err)
}

func listUserSpaceResources(w http.ResponseWriter, req *http.Request) {
	spaceNumber, err := pathInt64(req, "space_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.ListUserSpaceResources(req.Context(), pathParam(req, "username"), spaceNumber, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getUserSpaceResource(w http.ResponseWriter, req *http.Request) {
	spaceNumber, err := pathInt64(req, "space_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	resourceID, err := pathInt64(req, "space_resource_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetUserSpaceResource(req.Context(), pathParam(req, "username"), spaceNumber, resourceID)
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
