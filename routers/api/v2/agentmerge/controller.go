// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package agentmerge

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"gitea.dev/routers/api/v2/shared"

	"github.com/go-chi/chi/v5"
)

var service = NewService()

func getAgentMergeEnrollment(w http.ResponseWriter, req *http.Request) {
	pullNumber, err := pathInt64(req, "pull_number")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	value, err := service.GetAgentMergeEnrollment(req.Context(), chi.URLParam(req, "owner"), chi.URLParam(req, "repo"), pullNumber)
	writeServiceResult(w, value, err)
}

func writeError(w http.ResponseWriter, status int, message string) {
	shared.WriteJSON(w, status, map[string]string{"message": message})
}

// writeServiceResult renders a service response. TODO: map domain errors to
// 403/404 like the v1 API instead of falling back to 500.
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
