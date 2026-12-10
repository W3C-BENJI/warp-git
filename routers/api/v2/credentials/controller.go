// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package credentials

import (
	"errors"
	"net/http"

	"gitea.dev/modules/json"
	"gitea.dev/routers/api/v2/shared"
)

var service = NewService()

func revokeCredentials(w http.ResponseWriter, req *http.Request) {
	var opts RevokeOption
	if err := json.NewDecoder(req.Body).Decode(&opts); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(opts.Credentials) == 0 {
		writeError(w, http.StatusBadRequest, "credentials is required")
		return
	}
	value, err := service.RevokeCredentials(req.Context(), opts)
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
