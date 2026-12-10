// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package apps

import (
	"fmt"

	webhook_model "gitea.dev/models/webhook"
	"gitea.dev/modules/timeutil"
	webhook_module "gitea.dev/modules/webhook"

	"gorm.io/gorm"
)

// TODO: port the installation and marketplace models once those endpoints have
// real backing tables; they are GitHub compatibility placeholders today.

// OAuth2Application represents an OAuth2 client application.
type OAuth2Application struct {
	ID                         int64 `gorm:"primaryKey"`
	UID                        int64 `gorm:"index"`
	Name                       string
	ClientID                   string `gorm:"uniqueIndex"`
	ClientSecret               string
	ConfidentialClient         bool               `gorm:"not null;default:true"`
	SkipSecondaryAuthorization bool               `gorm:"not null;default:false"`
	EnableDeviceFlow           bool               `gorm:"not null;default:false"`
	RedirectURIs               []string           `gorm:"serializer:json;type:text"`
	CreatedUnix                timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix                timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (OAuth2Application) TableName() string {
	return "oauth2_application"
}

// OAuth2AuthorizationCode is a single-use code exchanged for an access token.
type OAuth2AuthorizationCode struct {
	ID                  int64        `gorm:"primaryKey"`
	Grant               *OAuth2Grant `gorm:"-"`
	GrantID             int64        `gorm:"index"`
	Code                string       `gorm:"uniqueIndex"`
	CodeChallenge       string
	CodeChallengeMethod string
	RedirectURI         string
	ValidUntil          timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (OAuth2AuthorizationCode) TableName() string {
	return "oauth2_authorization_code"
}

// OAuth2Grant represents a user's permission for an application.
type OAuth2Grant struct {
	ID             int64              `gorm:"primaryKey"`
	UserID         int64              `gorm:"index;uniqueIndex:oauth2_grant_user_application_device,priority:1"`
	Application    *OAuth2Application `gorm:"-"`
	ApplicationID  int64              `gorm:"index;uniqueIndex:oauth2_grant_user_application_device,priority:2"`
	Counter        int64              `gorm:"not null;default:1"`
	Scope          string             `gorm:"type:text"`
	Nonce          string             `gorm:"type:text"`
	CreatedUnix    timeutil.TimeStamp
	UpdatedUnix    timeutil.TimeStamp
	DeviceCodeHash string `gorm:"uniqueIndex:oauth2_grant_user_application_device,priority:3;not null;default:''"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (OAuth2Grant) TableName() string {
	return "oauth2_grant"
}

// Webhook represents a webhook owned by an application or the instance.
type Webhook struct {
	ID                           int64 `gorm:"primaryKey"`
	RepoID                       int64 `gorm:"index"`
	OwnerID                      int64 `gorm:"index"`
	IsSystemWebhook              bool
	URL                          string `gorm:"type:text"`
	Name                         string `gorm:"size:255;not null;default:''"`
	HTTPMethod                   string
	ContentType                  webhook_model.HookContentType
	Secret                       string                  `gorm:"type:text"`
	Events                       string                  `gorm:"type:text"`
	IsActive                     bool                    `gorm:"index"`
	Type                         webhook_module.HookType `gorm:"column:type;size:16"`
	Meta                         string                  `gorm:"type:text"`
	LastStatus                   webhook_module.HookStatus
	HeaderAuthorizationEncrypted string             `gorm:"type:text"`
	CreatedUnix                  timeutil.TimeStamp `gorm:"index"`
	UpdatedUnix                  timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Webhook) TableName() string {
	return "webhook"
}

// HookTask represents a single webhook delivery attempt.
type HookTask struct {
	ID              int64  `gorm:"primaryKey"`
	HookID          int64  `gorm:"index"`
	UUID            string `gorm:"uniqueIndex"`
	PayloadContent  string `gorm:"type:text"`
	PayloadVersion  int    `gorm:"not null;default:1"`
	EventType       webhook_module.HookEventType
	IsDelivered     bool
	Delivered       timeutil.TimeStampNano
	IsSucceed       bool
	RequestContent  string `gorm:"type:text"`
	ResponseContent string `gorm:"type:text"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (HookTask) TableName() string {
	return "hook_task"
}

// GetOAuth2ApplicationByClientID returns the OAuth2 application with the given client id.
func GetOAuth2ApplicationByClientID(db *gorm.DB, clientID string) (*OAuth2Application, error) {
	app := &OAuth2Application{}
	if err := db.Where("client_id = ?", clientID).First(app).Error; err != nil {
		return nil, fmt.Errorf("GetOAuth2ApplicationByClientID: %w", err)
	}
	return app, nil
}

// FindOAuth2ApplicationsByUID returns one page of applications owned by uid.
func FindOAuth2ApplicationsByUID(db *gorm.DB, uid int64, offset, limit int) ([]*OAuth2Application, error) {
	apps := make([]*OAuth2Application, 0, limit)
	if err := db.Where("uid = ?", uid).
		Order("id DESC").
		Offset(offset).
		Limit(limit).
		Find(&apps).Error; err != nil {
		return nil, fmt.Errorf("FindOAuth2ApplicationsByUID: %w", err)
	}
	return apps, nil
}

// FindHookTasksByHookID returns one page of deliveries for hookID, newest first.
func FindHookTasksByHookID(db *gorm.DB, hookID int64, offset, limit int) ([]*HookTask, error) {
	tasks := make([]*HookTask, 0, limit)
	if err := db.Where("hook_id = ?", hookID).
		Order("id DESC").
		Offset(offset).
		Limit(limit).
		Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("FindHookTasksByHookID: %w", err)
	}
	return tasks, nil
}
