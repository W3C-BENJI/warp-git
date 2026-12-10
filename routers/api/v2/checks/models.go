// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package checks

import (
	"errors"
	"fmt"
	"time"

	"gitea.dev/modules/timeutil"
	"gitea.dev/modules/util"

	"gorm.io/gorm"
)

// TODO: check runs and suites are backed by the Actions tables until dedicated
// check tables exist; annotations and suite preferences have no storage yet.
// TODO: port the remaining ActionRun and ActionRunJob columns once the
// services query them.

// ActionRun is the workflow run that backs a check suite.
type ActionRun struct {
	ID         int64 `gorm:"primaryKey"`
	Title      string
	RepoID     int64  `gorm:"uniqueIndex:idx_action_run_repo_index;index"`
	OwnerID    int64  `gorm:"index"`
	WorkflowID string `gorm:"index"`
	Index      int64  `gorm:"uniqueIndex:idx_action_run_repo_index"`
	Ref        string `gorm:"index"`
	CommitSHA  string `gorm:"index"`
	Event      string `gorm:"size:255"`
	Status     int    `gorm:"index"`
	Started    timeutil.TimeStamp
	Stopped    timeutil.TimeStamp
	Created    timeutil.TimeStamp
	Updated    timeutil.TimeStamp
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (ActionRun) TableName() string {
	return "action_run"
}

// ActionRunJob is the workflow job that backs a check run.
type ActionRunJob struct {
	ID        int64  `gorm:"primaryKey"`
	RunID     int64  `gorm:"index"`
	RepoID    int64  `gorm:"index"`
	OwnerID   int64  `gorm:"index"`
	CommitSHA string `gorm:"index"`
	Name      string `gorm:"size:255"`
	JobID     string `gorm:"size:255"`
	Status    int    `gorm:"index"`
	Started   timeutil.TimeStamp
	Stopped   timeutil.TimeStamp
	Created   timeutil.TimeStamp
	Updated   timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (ActionRunJob) TableName() string {
	return "action_run_job"
}

// CheckRun is the GitHub-compatible check run payload.
type CheckRun struct {
	ID          int64           `json:"id"`
	HeadSHA     string          `json:"head_sha"`
	ExternalID  string          `json:"external_id,omitempty"`
	Status      string          `json:"status"`
	Conclusion  string          `json:"conclusion,omitempty"`
	StartedAt   *time.Time      `json:"started_at,omitempty"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	Name        string          `json:"name"`
	Output      *CheckRunOutput `json:"output,omitempty"`
}

// CheckRunOutput is the output section of a check run payload.
type CheckRunOutput struct {
	Title            string `json:"title"`
	Summary          string `json:"summary"`
	Text             string `json:"text,omitempty"`
	AnnotationsCount int    `json:"annotations_count"`
	AnnotationsURL   string `json:"annotations_url,omitempty"`
}

// CheckRunAnnotation is one annotation attached to a check run.
type CheckRunAnnotation struct {
	Path            string `json:"path"`
	StartLine       int    `json:"start_line"`
	EndLine         int    `json:"end_line"`
	StartColumn     int    `json:"start_column,omitempty"`
	EndColumn       int    `json:"end_column,omitempty"`
	AnnotationLevel string `json:"annotation_level"`
	Message         string `json:"message"`
	Title           string `json:"title,omitempty"`
	RawDetails      string `json:"raw_details,omitempty"`
}

// CheckSuite is the GitHub-compatible check suite payload.
type CheckSuite struct {
	ID         int64  `json:"id"`
	HeadSHA    string `json:"head_sha"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion,omitempty"`
}

// CheckRunList is the paginated check run response envelope.
type CheckRunList struct {
	TotalCount int         `json:"total_count"`
	CheckRuns  []*CheckRun `json:"check_runs"`
}

// CheckSuiteList is the paginated check suite response envelope.
type CheckSuiteList struct {
	TotalCount  int           `json:"total_count"`
	CheckSuites []*CheckSuite `json:"check_suites"`
}

// GetActionRunJobByRepoAndID returns a job scoped to a repository.
func GetActionRunJobByRepoAndID(db *gorm.DB, repoID, jobID int64) (*ActionRunJob, error) {
	job := &ActionRunJob{}
	if err := db.Where("repo_id = ? AND id = ?", repoID, jobID).Take(job).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GetActionRunJobByRepoAndID: job %d: %w", jobID, util.ErrNotExist)
		}
		return nil, fmt.Errorf("GetActionRunJobByRepoAndID: %w", err)
	}
	return job, nil
}

// FindActionRunJobsByRepoAndCommit returns one page of jobs for a commit.
func FindActionRunJobsByRepoAndCommit(db *gorm.DB, repoID int64, commitSHA string, offset, limit int) ([]*ActionRunJob, error) {
	jobs := make([]*ActionRunJob, 0, limit)
	if err := db.Where("repo_id = ? AND commit_sha = ?", repoID, commitSHA).
		Order("id DESC").
		Offset(offset).
		Limit(limit).
		Find(&jobs).Error; err != nil {
		return nil, fmt.Errorf("FindActionRunJobsByRepoAndCommit: %w", err)
	}
	return jobs, nil
}
