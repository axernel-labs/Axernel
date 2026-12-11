package models

import "time"

type RunUsage struct {
	RunID               string `gorm:"type:uuid;primaryKey"`
	SessionID           string `gorm:"type:uuid;not null"`
	ProjectID           string `gorm:"type:uuid;not null"`
	ConfiguredModelID   string `gorm:"type:uuid;not null"`
	GatewayVirtualKeyID *string
	State               RunUsageState `gorm:"not null"`
	UnavailableReason   *RunUsageUnavailableReason
	Measurement         RunUsageMeasurement `gorm:"embedded"`
	RecordedAt          *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type RunUsageMeasurement struct {
	InputTokens           int64 `gorm:"not null"`
	CacheReadInputTokens  int64 `gorm:"not null"`
	CacheWriteInputTokens int64 `gorm:"not null"`
	OutputTokens          int64 `gorm:"not null"`
	ReasoningOutputTokens int64 `gorm:"not null"`
	Requests              int64 `gorm:"not null"`
	FailedRequests        int64 `gorm:"not null"`
	CostUSD               *float64
}

type SessionUsage struct {
	RecordedRuns    int64
	PendingRuns     int64
	UnavailableRuns int64
	Measurement     RunUsageMeasurement `gorm:"embedded"`
}

type ProjectUsage struct {
	Totals   ProjectUsageTotals
	ByDay    []ProjectUsageDay
	ByAgent  []ProjectUsageAgent
	Sessions []ProjectUsageSession
}

type ProjectUsageTotals struct {
	Sessions        int64
	RecordedRuns    int64
	PendingRuns     int64
	UnavailableRuns int64
	UnpricedRuns    int64
	Measurement     RunUsageMeasurement `gorm:"embedded"`
}

type ProjectUsageDay struct {
	Day                string
	ProjectUsageTotals `gorm:"embedded"`
}

type ProjectUsageAgent struct {
	AgentID            string
	ProjectUsageTotals `gorm:"embedded"`
}

type ProjectUsageSession struct {
	SessionID          string
	Name               string
	AgentID            string
	CreatedAt          time.Time
	ProjectUsageTotals `gorm:"embedded"`
}

type RunUsageState string

const (
	RunUsageStatePending     RunUsageState = "pending"
	RunUsageStateRecorded    RunUsageState = "recorded"
	RunUsageStateUnavailable RunUsageState = "unavailable"
)

type RunUsageUnavailableReason string

const RunUsageUnavailableDirectModelAccess RunUsageUnavailableReason = "direct_model_access"
