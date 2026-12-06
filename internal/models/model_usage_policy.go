package models

import (
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ModelUsagePolicy struct {
	ID            string                 `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID         string                 `gorm:"type:uuid;not null;uniqueIndex:model_usage_policies_org_unique"`
	MaxLimitUSD   float64                `gorm:"not null"`
	ResetDuration string                 `gorm:"not null"`
	Generation    int64                  `gorm:"not null;default:1"`
	Status        ModelUsagePolicyStatus `gorm:"type:jsonb;serializer:json;not null"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type ModelUsagePolicyStatus struct {
	GatewayCustomerID string             `json:"gatewayCustomerId,omitempty"`
	GatewayBudgetID   string             `json:"gatewayBudgetId,omitempty"`
	Conditions        []metav1.Condition `json:"conditions,omitempty"`
}

const ModelUsagePolicyGatewaySyncedCondition = "GatewaySynced"

const (
	ModelUsagePolicyReasonSyncPending = "SyncPending"
	ModelUsagePolicyReasonSyncFailed  = "SyncFailed"
	ModelUsagePolicyReasonSynced      = "Synced"
)

func (p ModelUsagePolicy) IsGatewaySynced() bool {
	condition := meta.FindStatusCondition(
		p.Status.Conditions,
		ModelUsagePolicyGatewaySyncedCondition,
	)

	return condition != nil &&
		condition.Status == metav1.ConditionTrue &&
		condition.ObservedGeneration == p.Generation
}
