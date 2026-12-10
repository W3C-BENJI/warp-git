// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package shared

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

// ErrORMUnavailable is returned until the v2 GORM handle is bound to a database.
var ErrORMUnavailable = errors.New("v2 GORM handle is not bound")

// ORM returns the GORM handle used by the v2 API models.
// TODO: bind this to the *sql.DB owned by models/db and pick the dialector from
// setting.Database.Type (sqlite, mysql, postgres or mssql).
func ORM(_ context.Context) (*gorm.DB, error) {
	return nil, ErrORMUnavailable
}
