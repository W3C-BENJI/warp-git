// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package ratelimit

import (
	"errors"
	"net/http"

	"gitea.dev/routers/api/v2/shared"
)

var service = NewService()

func getRateLimit(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetRateLimit(req.Context())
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
