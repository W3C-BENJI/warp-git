// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package packages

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

func listOrgPackages(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListOrgPackages(req.Context(), pathParam(req, "org"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getOrgPackage(w http.ResponseWriter, req *http.Request) {
	packageType, packageName := packageParams(req)
	value, err := service.GetOrgPackage(req.Context(), pathParam(req, "org"), packageType, packageName)
	writeServiceResult(w, value, err)
}

func listOrgPackageVersions(w http.ResponseWriter, req *http.Request) {
	packageType, packageName := packageParams(req)
	value, err := service.ListOrgPackageVersions(req.Context(), pathParam(req, "org"), packageType, packageName, pageOptions(req))
	writeServiceResult(w, value, err)
}

func getOrgPackageVersion(w http.ResponseWriter, req *http.Request) {
	versionID, err := pathInt64(req, "package_version_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	packageType, packageName := packageParams(req)
	value, err := service.GetOrgPackageVersion(req.Context(), pathParam(req, "org"), packageType, packageName, versionID)
	writeServiceResult(w, value, err)
}

func listAuthenticatedUserPackages(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListAuthenticatedUserPackages(req.Context(), pageOptions(req))
	writeServiceResult(w, value, err)
}

func listUserPackages(w http.ResponseWriter, req *http.Request) {
	value, err := service.ListUserPackages(req.Context(), pathParam(req, "username"), pageOptions(req))
	writeServiceResult(w, value, err)
}

func getUserPackage(w http.ResponseWriter, req *http.Request) {
	packageType, packageName := packageParams(req)
	value, err := service.GetUserPackage(req.Context(), pathParam(req, "username"), packageType, packageName)
	writeServiceResult(w, value, err)
}

func listUserPackageVersions(w http.ResponseWriter, req *http.Request) {
	packageType, packageName := packageParams(req)
	value, err := service.ListUserPackageVersions(req.Context(), pathParam(req, "username"), packageType, packageName, pageOptions(req))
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

func packageParams(req *http.Request) (packageType, packageName string) {
	return chi.URLParam(req, "package_type"), chi.URLParam(req, "package_name")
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
