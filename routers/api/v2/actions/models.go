// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"errors"
	"fmt"
	"slices"
	"time"

	repo_model "gitea.dev/models/repo"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/timeutil"
	"gitea.dev/modules/util"
	webhook_module "gitea.dev/modules/webhook"

	"gorm.io/gorm"
)

// TODO: these models are copies of models/actions so the v2 API can evolve its
// own query layer. The legacy models still own the schema, so do not call
// db.RegisterModel here until the package is wired into migrations.
// TODO: port ActionScopedWorkflow and the remaining action tables once the
// run/job/artifact endpoints are implemented.
// TODO: GORM auto timestamps are not wired; Created/Updated keep their
// timeutil.TimeStamp type and must be set by the caller.

// Status represents the status of a run, job, task or step.
type Status int

const (
	StatusUnknown Status = iota
	StatusSuccess
	StatusFailure
	StatusCancelled
	StatusSkipped
	StatusWaiting
	StatusRunning
	StatusBlocked
	StatusCancelling
	StatusPending
)

var statusNames = map[Status]string{
	StatusUnknown:    "unknown",
	StatusWaiting:    "waiting",
	StatusRunning:    "running",
	StatusSuccess:    "success",
	StatusFailure:    "failure",
	StatusCancelled:  "cancelled",
	StatusCancelling: "cancelling",
	StatusSkipped:    "skipped",
	StatusBlocked:    "blocked",
	StatusPending:    "pending",
}

func (s Status) String() string {
	return statusNames[s]
}

func (s Status) IsDone() bool {
	return s.In(StatusSuccess, StatusFailure, StatusCancelled, StatusSkipped)
}

func (s Status) HasRun() bool {
	return s.In(StatusSuccess, StatusFailure)
}

func (s Status) In(statuses ...Status) bool {
	return slices.Contains(statuses, s)
}

// ArtifactStatus is the status of an artifact.
type ArtifactStatus int64

const (
	ArtifactStatusUploadPending ArtifactStatus = iota + 1
	ArtifactStatusUploadConfirmed
	ArtifactStatusUploadError
	ArtifactStatusExpired
	ArtifactStatusPendingDeletion
	ArtifactStatusDeleted
)

func (status ArtifactStatus) String() string {
	switch status {
	case ArtifactStatusUploadPending:
		return "upload is not yet completed"
	case ArtifactStatusUploadConfirmed:
		return "upload is completed"
	case ArtifactStatusUploadError:
		return "upload failed"
	case ArtifactStatusExpired:
		return "expired"
	case ArtifactStatusPendingDeletion:
		return "pending deletion"
	case ArtifactStatusDeleted:
		return "deleted"
	default:
		return "unknown"
	}
}

// LogIndexes maps log line numbers to byte offsets.
type LogIndexes []int64

// ActionRun represents a run of a workflow file.
type ActionRun struct {
	ID                int64
	Title             string
	RepoID            int64                  `gorm:"uniqueIndex:idx_action_run_repo_index;index:idx_action_run_repo_status"`
	Repo              *repo_model.Repository `gorm:"-"`
	OwnerID           int64                  `gorm:"index"`
	WorkflowID        string                 `gorm:"index"`
	Index             int64                  `gorm:"uniqueIndex:idx_action_run_repo_index"`
	TriggerUserID     int64                  `gorm:"index"`
	TriggerUser       *user_model.User       `gorm:"-"`
	ScheduleID        int64
	Ref               string `gorm:"index"`
	IsRefDeleted      bool   `gorm:"-"`
	CommitSHA         string `gorm:"index"`
	IsForkPullRequest bool
	NeedApproval      bool
	ApprovedBy        int64 `gorm:"index"`
	Event             webhook_module.HookEventType
	EventPayload      string `gorm:"type:text"`
	TriggerEvent      string
	Status            Status `gorm:"index;index:idx_action_run_repo_status"`
	Version           int
	RawConcurrency    string `gorm:"type:text"`
	WorkflowRepoID    int64
	WorkflowCommitSHA string `gorm:"size:64"`
	WorkflowRef       string `gorm:"size:255"`
	IsScopedRun       bool
	Started           timeutil.TimeStamp
	Stopped           timeutil.TimeStamp
	PreviousDuration  time.Duration
	LatestAttemptID   int64 `gorm:"index"`
	Created           timeutil.TimeStamp
	Updated           timeutil.TimeStamp
}

func (ActionRun) TableName() string {
	return "action_run"
}

// ActionRunAttempt represents a single execution attempt of an ActionRun.
type ActionRunAttempt struct {
	ID                int64
	RepoID            int64      `gorm:"index:idx_action_run_attempt_repo_concurrency_status"`
	RunID             int64      `gorm:"uniqueIndex:idx_action_run_attempt_run_attempt"`
	Run               *ActionRun `gorm:"-"`
	Attempt           int64      `gorm:"uniqueIndex:idx_action_run_attempt_run_attempt"`
	TriggerUserID     int64
	TriggerUser       *user_model.User `gorm:"-"`
	ConcurrencyGroup  string           `gorm:"index:idx_action_run_attempt_repo_concurrency_status"`
	ConcurrencyCancel bool
	Status            Status `gorm:"index:idx_action_run_attempt_repo_concurrency_status"`
	Started           timeutil.TimeStamp
	Stopped           timeutil.TimeStamp
	Created           timeutil.TimeStamp
	Updated           timeutil.TimeStamp
}

func (ActionRunAttempt) TableName() string {
	return "action_run_attempt"
}

// ActionRunJob represents a job of a run.
type ActionRunJob struct {
	ID                int64
	RunID             int64                  `gorm:"index"`
	Run               *ActionRun             `gorm:"-"`
	RepoID            int64                  `gorm:"index:idx_action_run_job_repo_concurrency;index:idx_action_run_job_repo_status"`
	Repo              *repo_model.Repository `gorm:"-"`
	OwnerID           int64                  `gorm:"index"`
	CommitSHA         string                 `gorm:"index"`
	IsForkPullRequest bool
	Name              string `gorm:"size:255"`
	Attempt           int64
	WorkflowPayload   []byte
	JobID             string   `gorm:"size:255"`
	Needs             []string `gorm:"serializer:json;type:text"`
	RunsOn            []string `gorm:"serializer:json;type:text"`
	RunsOnGroup       string   `gorm:"size:255"`
	TaskID            int64
	SourceTaskID      int64
	Status            Status `gorm:"index;index:idx_action_run_job_repo_status"`
	RawConcurrency    string `gorm:"type:text"`

	IsConcurrencyEvaluated  bool
	ConcurrencyGroup        string `gorm:"index:idx_action_run_job_repo_concurrency"`
	ConcurrencyCancel       bool
	TokenPermissions        *repo_model.ActionsTokenPermissions `gorm:"serializer:json;type:text"`
	MaxParallel             int
	IsMatrixDeferred        bool
	DeferredMatrixPayload   []byte
	RunAttemptID            int64 `gorm:"index"`
	AttemptJobID            int64 `gorm:"index"`
	WorkflowSourceRepoID    int64
	WorkflowSourceCommitSHA string `gorm:"size:64"`

	IsReusableCaller        bool
	IsExpanded              bool
	CallUses                string `gorm:"size:512"`
	ReusableWorkflowContent []byte
	ReusableWorkflowRef     string `gorm:"size:512"`
	CallSecrets             string `gorm:"type:text"`
	CallPayload             string `gorm:"type:text"`
	ParentJobID             int64  `gorm:"index"`
	ContinueOnError         bool

	Started timeutil.TimeStamp
	Stopped timeutil.TimeStamp
	Created timeutil.TimeStamp
	Updated timeutil.TimeStamp `gorm:"index"`
}

func (ActionRunJob) TableName() string {
	return "action_run_job"
}

// ActionRunner represents a runner machine. Exactly one of OwnerID and RepoID
// is non-zero for scoped runners; both are zero for a global runner.
type ActionRunner struct {
	ID                   int64
	UUID                 string                 `gorm:"type:char(36);uniqueIndex"`
	Name                 string                 `gorm:"size:255"`
	Version              string                 `gorm:"size:64"`
	OwnerID              int64                  `gorm:"index"`
	Owner                *user_model.User       `gorm:"-"`
	RepoID               int64                  `gorm:"index"`
	Repo                 *repo_model.Repository `gorm:"-"`
	Description          string                 `gorm:"type:text"`
	Base                 int
	RepoRange            string
	Token                string `gorm:"-"`
	TokenHash            string `gorm:"uniqueIndex"`
	TokenSalt            string
	LastOnline           timeutil.TimeStamp `gorm:"index"`
	LastActive           timeutil.TimeStamp `gorm:"index"`
	AgentLabels          []string           `gorm:"serializer:json;type:text"`
	GroupID              int64              `gorm:"index"`
	Group                *ActionRunnerGroup `gorm:"-"`
	Ephemeral            bool
	IsDisabled           bool
	HasCancellingSupport bool
	Created              timeutil.TimeStamp
	Updated              timeutil.TimeStamp
	Deleted              timeutil.TimeStamp
}

func (ActionRunner) TableName() string {
	return "action_runner"
}

// ActionRunnerToken represents a runner registration token.
type ActionRunnerToken struct {
	ID       int64
	Token    string                 `gorm:"uniqueIndex"`
	OwnerID  int64                  `gorm:"index"`
	Owner    *user_model.User       `gorm:"-"`
	RepoID   int64                  `gorm:"index"`
	Repo     *repo_model.Repository `gorm:"-"`
	GroupID  int64
	IsActive bool
	Created  timeutil.TimeStamp
	Updated  timeutil.TimeStamp
	Deleted  timeutil.TimeStamp
}

func (ActionRunnerToken) TableName() string {
	return "action_runner_token"
}

type ActionRunnerGroup struct {
	ID                      int64  `gorm:"primaryKey"`
	OwnerID                 int64  `gorm:"uniqueIndex:idx_action_runner_group_owner_name"`
	Name                    string `gorm:"size:255"`
	LowerName               string `gorm:"size:255;uniqueIndex:idx_action_runner_group_owner_name"`
	IncludesAllRepositories bool
}

func (ActionRunnerGroup) TableName() string {
	return "action_runner_group"
}

type ActionRunnerAccess struct {
	ID      int64 `gorm:"primaryKey"`
	GroupID int64 `gorm:"uniqueIndex:idx_action_runner_access_group_repo"`
	RepoID  int64 `gorm:"index;uniqueIndex:idx_action_runner_access_group_repo"`
}

func (ActionRunnerAccess) TableName() string {
	return "action_runner_access"
}

// ActionSchedule represents a schedule of a workflow file.
type ActionSchedule struct {
	ID            int64
	Title         string
	Specs         []string               `gorm:"serializer:json;type:text"`
	RepoID        int64                  `gorm:"index"`
	Repo          *repo_model.Repository `gorm:"-"`
	OwnerID       int64                  `gorm:"index"`
	WorkflowID    string
	TriggerUserID int64
	TriggerUser   *user_model.User `gorm:"-"`
	Ref           string
	CommitSHA     string
	Event         webhook_module.HookEventType
	EventPayload  string `gorm:"type:text"`
	Content       []byte
	Created       timeutil.TimeStamp
	Updated       timeutil.TimeStamp
}

func (ActionSchedule) TableName() string {
	return "action_schedule"
}

// ActionScheduleSpec represents a schedule spec of a workflow file.
type ActionScheduleSpec struct {
	ID         int64
	RepoID     int64                  `gorm:"index"`
	Repo       *repo_model.Repository `gorm:"-"`
	ScheduleID int64                  `gorm:"index"`
	Schedule   *ActionSchedule        `gorm:"-"`
	Next       timeutil.TimeStamp     `gorm:"index"`
	Prev       timeutil.TimeStamp
	Spec       string
	Created    timeutil.TimeStamp
	Updated    timeutil.TimeStamp
}

func (ActionScheduleSpec) TableName() string {
	return "action_schedule_spec"
}

// ActionTask represents a distribution of a job.
type ActionTask struct {
	ID         int64
	JobID      int64
	Job        *ActionRunJob     `gorm:"-"`
	Steps      []*ActionTaskStep `gorm:"-"`
	Attempt    int64
	RunnerID   int64              `gorm:"index"`
	RunnerName string             `gorm:"size:255"`
	Status     Status             `gorm:"index"`
	Started    timeutil.TimeStamp `gorm:"index"`
	Stopped    timeutil.TimeStamp `gorm:"index:idx_action_task_stopped_log_expired"`

	RepoID            int64  `gorm:"index"`
	OwnerID           int64  `gorm:"index"`
	CommitSHA         string `gorm:"index"`
	IsForkPullRequest bool

	Token          string `gorm:"-"`
	TokenHash      string `gorm:"uniqueIndex"`
	TokenSalt      string
	TokenLastEight string `gorm:"index"`

	LogFilename  string
	LogInStorage bool
	LogLength    int64
	LogSize      int64
	// LogIndexes uses a custom varint blob format, not JSON.
	LogIndexes LogIndexes `gorm:"-"`
	LogExpired bool       `gorm:"index:idx_action_task_stopped_log_expired"`

	Created timeutil.TimeStamp
	Updated timeutil.TimeStamp `gorm:"index"`
}

func (ActionTask) TableName() string {
	return "action_task"
}

// ActionTaskStep represents a step of ActionTask.
type ActionTaskStep struct {
	ID        int64
	Name      string `gorm:"size:255"`
	TaskID    int64  `gorm:"index;uniqueIndex:idx_action_task_step_task_index"`
	Index     int64  `gorm:"index;uniqueIndex:idx_action_task_step_task_index"`
	RepoID    int64  `gorm:"index"`
	Status    Status `gorm:"index"`
	LogIndex  int64
	LogLength int64
	Stage     int64
	Number    int64
	Started   timeutil.TimeStamp
	Stopped   timeutil.TimeStamp
	Created   timeutil.TimeStamp
	Updated   timeutil.TimeStamp
}

func (ActionTaskStep) TableName() string {
	return "action_task_step"
}

// ActionTaskOutput represents an output of ActionTask.
type ActionTaskOutput struct {
	ID          int64
	TaskID      int64  `gorm:"uniqueIndex:idx_action_task_output_task_id_output_key"`
	OutputKey   string `gorm:"size:255;uniqueIndex:idx_action_task_output_task_id_output_key"`
	OutputValue string `gorm:"type:text"`
}

func (ActionTaskOutput) TableName() string {
	return "action_task_output"
}

// ActionArtifact is a file stored in the artifact storage.
type ActionArtifact struct {
	ID                    int64 `gorm:"primaryKey"`
	RunID                 int64 `gorm:"index;uniqueIndex:idx_action_artifact_runid_attempt_name_path"`
	RunAttemptID          int64 `gorm:"uniqueIndex:idx_action_artifact_runid_attempt_name_path"`
	RunnerID              int64
	RepoID                int64 `gorm:"index"`
	OwnerID               int64
	CommitSHA             string
	StoragePath           string
	FileSize              int64
	FileCompressedSize    int64
	ContentEncodingOrType string         `gorm:"column:content_encoding"`
	ArtifactPath          string         `gorm:"index;uniqueIndex:idx_action_artifact_runid_attempt_name_path"`
	ArtifactName          string         `gorm:"index;uniqueIndex:idx_action_artifact_runid_attempt_name_path"`
	Status                ArtifactStatus `gorm:"index"`
	CreatedUnix           timeutil.TimeStamp
	UpdatedUnix           timeutil.TimeStamp `gorm:"index"`
	ExpiredUnix           timeutil.TimeStamp `gorm:"index"`
}

func (ActionArtifact) TableName() string {
	return "action_artifact"
}

// ActionVariable represents an actions variable.
type ActionVariable struct {
	ID          int64  `gorm:"primaryKey"`
	OwnerID     int64  `gorm:"uniqueIndex:idx_action_variable_owner_repo_name"`
	RepoID      int64  `gorm:"index;uniqueIndex:idx_action_variable_owner_repo_name"`
	Name        string `gorm:"uniqueIndex:idx_action_variable_owner_repo_name"`
	Data        string `gorm:"type:text"`
	Description string `gorm:"type:text"`
	CreatedUnix timeutil.TimeStamp
	UpdatedUnix timeutil.TimeStamp
}

func (ActionVariable) TableName() string {
	return "action_variable"
}

// GetRunByRepoAndID returns a run scoped to a repository.
func GetRunByRepoAndID(db *gorm.DB, repoID, runID int64) (*ActionRun, error) {
	run := &ActionRun{}
	if err := db.Where("repo_id = ? AND id = ?", repoID, runID).Take(run).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GetRunByRepoAndID: run %d: %w", runID, util.ErrNotExist)
		}
		return nil, fmt.Errorf("GetRunByRepoAndID: %w", err)
	}
	return run, nil
}

// GetRunJobByRepoAndID returns a job scoped to a repository.
func GetRunJobByRepoAndID(db *gorm.DB, repoID, jobID int64) (*ActionRunJob, error) {
	job := &ActionRunJob{}
	if err := db.Where("repo_id = ? AND id = ?", repoID, jobID).Take(job).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GetRunJobByRepoAndID: job %d: %w", jobID, util.ErrNotExist)
		}
		return nil, fmt.Errorf("GetRunJobByRepoAndID: %w", err)
	}
	return job, nil
}

// TODO: add FindRunJobsByRunID, GetArtifactByRepoAndID, FindArtifactsByRepo and
// FindRunnersByRepo when their services are implemented.

// FindRunsByRepo returns one page of runs for a repository and the total count.
func FindRunsByRepo(db *gorm.DB, repoID int64, page, perPage int) ([]*ActionRun, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = defaultPageSize
	}

	runs := make([]*ActionRun, 0, perPage)
	if err := db.Where("repo_id = ?", repoID).Order("id DESC").
		Limit(perPage).Offset((page - 1) * perPage).Find(&runs).Error; err != nil {
		return nil, 0, fmt.Errorf("FindRunsByRepo: %w", err)
	}

	var total int64
	if err := db.Model(&ActionRun{}).Where("repo_id = ?", repoID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("FindRunsByRepo: %w", err)
	}
	return runs, total, nil
}
