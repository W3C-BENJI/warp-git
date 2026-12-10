// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hostedcompute

import "time"

// TODO: hosted compute has no persistent storage yet, so this file holds the
// request and response payloads instead of GORM models. Add the DB-backed
// structs with gorm tags, TableName and db *gorm.DB query helpers here once the
// network configuration storage lands.

// NetworkConfiguration is a hosted compute network configuration.
type NetworkConfiguration struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	CreatedAt          time.Time `json:"created_at"`
	NetworkSettingsIDs []string  `json:"network_settings_ids"`
	ComputeService     string    `json:"compute_service"`
	FailoverEnabled    bool      `json:"failover_enabled"`
}

// NetworkConfigurationList is the paginated network configuration response.
type NetworkConfigurationList struct {
	TotalCount            int                     `json:"total_count"`
	NetworkConfigurations []*NetworkConfiguration `json:"network_configurations"`
}

// NetworkSettings is the network settings attached to a configuration.
type NetworkSettings struct {
	ID                          string    `json:"id"`
	Name                        string    `json:"name"`
	CreatedAt                   time.Time `json:"created_at"`
	SubnetID                    string    `json:"subnet_id"`
	CloudProviderRegion         string    `json:"cloud_provider_region"`
	CloudProviderResourceGroup  string    `json:"cloud_provider_resource_group"`
	CloudProviderSubscriptionID string    `json:"cloud_provider_subscription_id"`
	CloudProviderVNet           string    `json:"cloud_provider_vnet"`
}

// CreateNetworkConfigurationRequest is the payload for creating a configuration.
type CreateNetworkConfigurationRequest struct {
	Name               string   `json:"name"`
	ComputeService     string   `json:"compute_service"`
	NetworkSettingsIDs []string `json:"network_settings_ids"`
	FailoverEnabled    bool     `json:"failover_enabled"`
}

// UpdateNetworkConfigurationRequest is the payload for updating a configuration.
type UpdateNetworkConfigurationRequest struct {
	Name            string `json:"name"`
	ComputeService  string `json:"compute_service"`
	FailoverEnabled bool   `json:"failover_enabled"`
}
