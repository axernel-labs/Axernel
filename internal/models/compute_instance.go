package models

import (
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	ComputeInstanceSupervisorExecutablePath    = "/axernel/bin/supervisor"
	ComputeInstanceWorkspaceDirectory          = "/workspace"
	ComputeInstanceSessionDirectory            = "/axernel/state/sessions"
	ComputeInstanceSkillBundlesDirectory       = "/axernel/skill-bundles"
	ComputeInstanceArtifactsDirectory          = "/workspace/artifacts"
	ComputeInstanceAttachmentsDirectory        = "/workspace/attachments"
	ComputeInstanceSessionAttachmentsDirectory = "/workspace/attachments/session"
)

type ComputeInstance struct {
	ID                string                `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Labels            map[string]string     `gorm:"type:jsonb;serializer:json"`
	Annotations       map[string]string     `gorm:"type:jsonb;serializer:json"`
	Spec              ComputeInstanceSpec   `gorm:"embedded"`
	Status            ComputeInstanceStatus `gorm:"type:jsonb;serializer:json;not null"`
	ActiveRunID       *string               `gorm:"type:uuid"`
	DeletionTimestamp *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type ComputeInstanceStartupMode string

const (
	ComputeInstanceStartupDefault ComputeInstanceStartupMode = "Default"
	ComputeInstanceStartupWait    ComputeInstanceStartupMode = "Wait"
)

type SupervisorToken struct {
	SecretID      string `gorm:"type:uuid" json:"secretId"`
	SecretKeyName string `json:"secretKeyName"`
}

type CheckpointRestoreSpec struct {
	CheckpointRunID string `gorm:"type:uuid" json:"checkpointRunId"`
}

type ComputeInstanceSpec struct {
	CheckpointRestore    *CheckpointRestoreSpec     `gorm:"embedded" json:"checkpointRestore,omitempty"`
	SupervisorToken      *SupervisorToken           `gorm:"embedded;embeddedPrefix:supervisor_token_" json:"supervisorToken,omitempty"`
	StartupMode          ComputeInstanceStartupMode `gorm:"not null" json:"startupMode"`
	SessionID            string                     `gorm:"type:uuid;not null" json:"sessionId"`
	ProviderID           string                     `gorm:"type:uuid;not null" json:"providerId"`
	EnvironmentVersionID string                     `gorm:"type:uuid;not null" json:"environmentVersionId"`
	MaxLifetimeMinutes   *int32                     `json:"maxLifetimeMinutes,omitempty"`
	IdleTimeoutMinutes   *int32                     `json:"idleTimeoutMinutes,omitempty"`
}

type ComputeInstanceStatus struct {
	RestoredCheckpointRunID *string              `json:"restoredCheckpointRunId,omitempty"`
	ProviderResourceID      string               `json:"providerResourceId,omitempty"`
	Phase                   ComputeInstancePhase `json:"phase,omitempty"`
	Conditions              []metav1.Condition   `json:"conditions,omitempty"`
	ExpiresAt               *time.Time           `json:"expiresAt,omitempty"`
	IdleSince               *time.Time           `json:"idleSince,omitempty"`
}

func (s ComputeInstanceStatus) IsCheckpointRestored(checkpointRunID string) bool {
	return s.RestoredCheckpointRunID != nil && *s.RestoredCheckpointRunID == checkpointRunID &&
		meta.IsStatusConditionTrue(s.Conditions, ComputeInstanceCheckpointRestoredCondition)
}

func (s *ComputeInstanceStatus) MarkCheckpointRestored(checkpointRunID string) {
	s.RestoredCheckpointRunID = &checkpointRunID
	meta.SetStatusCondition(&s.Conditions, metav1.Condition{
		Type:    ComputeInstanceCheckpointRestoredCondition,
		Status:  metav1.ConditionTrue,
		Reason:  ComputeInstanceReasonRestoreCompleted,
		Message: "The pinned checkpoint was restored.",
	})
}

func (s ComputeInstanceStatus) IsCheckpointRestoreFailed() bool {
	return meta.IsStatusConditionFalse(
		s.Conditions,
		ComputeInstanceCheckpointRestoredCondition,
	)
}

func (s *ComputeInstanceStatus) MarkCheckpointRestoreFailed() {
	s.Phase = ComputeInstanceFailed
	meta.SetStatusCondition(&s.Conditions, metav1.Condition{
		Type:    ComputeInstanceCheckpointRestoredCondition,
		Status:  metav1.ConditionFalse,
		Reason:  ComputeInstanceReasonRestoreFailed,
		Message: "The checkpoint snapshot is unavailable.",
	})
}

func (s ComputeInstanceStatus) SessionAttachmentsStaged() bool {
	return meta.IsStatusConditionTrue(s.Conditions, ComputeInstanceSessionAttachmentsStagedCondition)
}

type ComputeInstancePhase string

const (
	ComputeInstancePending  ComputeInstancePhase = "Pending"
	ComputeInstanceStarting ComputeInstancePhase = "Starting"
	ComputeInstanceReady    ComputeInstancePhase = "Ready"
	ComputeInstanceFailed   ComputeInstancePhase = "Failed"
	ComputeInstanceDeleting ComputeInstancePhase = "Deleting"
	ComputeInstanceGone     ComputeInstancePhase = "Gone"
)

const (
	ComputeInstanceReadyCondition                    = "Ready"
	ComputeInstanceCheckpointRestoredCondition       = "CheckpointRestored"
	ComputeInstanceSessionAttachmentsStagedCondition = "SessionAttachmentsStaged"
)

const (
	ComputeInstanceReasonInspectionFailed = "ProviderInspectionFailed"
	ComputeInstanceReasonStarting         = "ProviderInstanceStarting"
	ComputeInstanceReasonRunning          = "ProviderInstanceRunning"
	ComputeInstanceReasonStopped          = "ProviderInstanceStopped"
	ComputeInstanceReasonDeleting         = "DeletionRequested"
	ComputeInstanceReasonGone             = "ProviderInstanceAbsent"
)

const (
	ComputeInstanceReasonComputeLost      = "ComputeLost"
	ComputeInstanceReasonComputeExpired   = "ComputeExpired"
	ComputeInstanceReasonRestoreFailed    = "RestoreFailed"
	ComputeInstanceReasonRestoreCompleted = "RestoreCompleted"
	ComputeInstanceReasonUploadCompleted  = "UploadCompleted"
)
