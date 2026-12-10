// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"errors"
	"net/http"

	"gitea.dev/modules/auth/httpauth"
	"gitea.dev/routers/api/v2/shared"
)

var service = NewService()

// TODO: the POST routes in Routes still use the shared echo fallback. Auth has
// no list endpoint, so pagination is not parsed here.

func getStatus(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetStatus(req.Context(), bearerToken(req))
	writeServiceResult(w, value, err)
}

func getToken(w http.ResponseWriter, req *http.Request) {
	value, err := service.GetToken(req.Context(), bearerToken(req))
	writeServiceResult(w, value, err)
}

func writeError(w http.ResponseWriter, status int, message string) {
	shared.WriteJSON(w, status, map[string]string{"message": message})
}

// writeServiceResult renders a service response. TODO: map domain errors to
// 401/403 like the v1 API instead of falling back to 500.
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

func bearerToken(req *http.Request) string {
	parsed, _ := httpauth.ParseAuthorizationHeader(req.Header.Get("Authorization"))
	if parsed.BearerToken == nil {
		return ""
	}
	return parsed.BearerToken.Token
}
