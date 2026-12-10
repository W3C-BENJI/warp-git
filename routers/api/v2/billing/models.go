// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package billing

// TODO: this group has no persisted tables yet; the structs below are the
// GitHub-compatible request/response DTOs. Port the billing models here once
// budgets and usage reports are stored instead of being computed on demand.

// Budget is an organization spending budget.
type Budget struct {
	ID                  int64   `json:"id"`
	BudgetAmount        float64 `json:"budget_amount"`
	PreventFurtherUsage bool    `json:"prevent_further_usage"`
	BudgetEntity        string  `json:"budget_entity"`
	BudgetType          string  `json:"budget_type"`
	BudgetScope         string  `json:"budget_scope"`
}

// BudgetList is a page of organization budgets.
type BudgetList struct {
	TotalCount int       `json:"total_count"`
	Budgets    []*Budget `json:"budgets"`
}

// UsageTimePeriod identifies the period a usage report covers.
type UsageTimePeriod struct {
	Year  int `json:"year"`
	Month int `json:"month"`
}

// UsageItem is one line of a billing usage report.
type UsageItem struct {
	Date             string  `json:"date"`
	Product          string  `json:"product"`
	SKU              string  `json:"sku"`
	Quantity         int64   `json:"quantity"`
	UnitType         string  `json:"unitType"`
	PricePerUnit     float64 `json:"pricePerUnit"`
	GrossAmount      float64 `json:"grossAmount"`
	DiscountAmount   float64 `json:"discountAmount"`
	NetAmount        float64 `json:"netAmount"`
	OrganizationName string  `json:"organizationName,omitempty"`
	RepositoryName   string  `json:"repositoryName,omitempty"`
}

// UsageReport is the response of the billing usage report endpoints.
type UsageReport struct {
	UsageItems []*UsageItem `json:"usageItems"`
}

// UsageSummary is the response of the billing usage summary endpoints.
type UsageSummary struct {
	TimePeriod UsageTimePeriod `json:"timePeriod"`
	UsageItems []*UsageItem    `json:"usageItems"`
}

// ActionsMinutesBreakdown splits used Actions minutes by runner platform.
type ActionsMinutesBreakdown struct {
	UBUNTU  int `json:"UBUNTU"`
	MACOS   int `json:"MACOS"`
	WINDOWS int `json:"WINDOWS"`
}

// ActionsBilling is the response of the Actions billing endpoints.
type ActionsBilling struct {
	TotalMinutesUsed     int                     `json:"total_minutes_used"`
	IncludedMinutes      int                     `json:"included_minutes"`
	TotalPaidMinutesUsed int                     `json:"total_paid_minutes_used"`
	MinutesUsedBreakdown ActionsMinutesBreakdown `json:"minutes_used_breakdown"`
}

// PackagesBilling is the response of the Packages billing endpoints.
type PackagesBilling struct {
	TotalGigabytesBandwidthUsed     int `json:"total_gigabytes_bandwidth_used"`
	TotalPaidGigabytesBandwidthUsed int `json:"total_paid_gigabytes_bandwidth_used"`
	IncludedGigabytesBandwidth      int `json:"included_gigabytes_bandwidth"`
}

// SharedStorageBilling is the response of the shared storage billing endpoints.
type SharedStorageBilling struct {
	DaysLeftInBillingCycle       int `json:"days_left_in_billing_cycle"`
	EstimatedPaidStorageForMonth int `json:"estimated_paid_storage_for_month"`
	EstimatedStorageForMonth     int `json:"estimated_storage_for_month"`
}
