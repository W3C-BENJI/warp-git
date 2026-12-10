// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package migrations

import (
	"fmt"

	"gitea.dev/modules/structs"
	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: import progress, commit author mappings and LFS preference are derived
// from the task payload and repository state; port those models when their
// endpoints are implemented.

// Task records a repository migration job. It is shared with the task queue.
type Task struct {
	ID             int64 `gorm:"primaryKey"`
	DoerID         int64 `gorm:"index"`
	OwnerID        int64 `gorm:"index"`
	RepoID         int64 `gorm:"index"`
	Type           structs.TaskType
	Status         structs.TaskStatus `gorm:"index"`
	StartTime      timeutil.TimeStamp
	EndTime        timeutil.TimeStamp
	PayloadContent string             `gorm:"type:text"`
	Message        string             `gorm:"type:text"`
	Created        timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Task) TableName() string {
	return "task"
}

// FindMigrateTasksByOwnerID returns one page of migration tasks owned by ownerID.
func FindMigrateTasksByOwnerID(db *gorm.DB, ownerID int64, offset, limit int) ([]*Task, error) {
	tasks := make([]*Task, 0, limit)
	if err := db.Where("owner_id = ? AND type = ?", ownerID, structs.TaskTypeMigrateRepo).
		Order("id DESC").
		Offset(offset).
		Limit(limit).
		Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("FindMigrateTasksByOwnerID: %w", err)
	}
	return tasks, nil
}

// GetMigrateTaskByID returns the migration task owned by ownerID.
func GetMigrateTaskByID(db *gorm.DB, id, ownerID int64) (*Task, error) {
	task := &Task{}
	if err := db.Where("id = ? AND owner_id = ? AND type = ?", id, ownerID, structs.TaskTypeMigrateRepo).
		First(task).Error; err != nil {
		return nil, fmt.Errorf("GetMigrateTaskByID: %w", err)
	}
	return task, nil
}
