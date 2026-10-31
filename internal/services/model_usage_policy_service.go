package services

import (
	"context"
	"math"
	"strings"
	"time"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/worker/modelusagepolicy"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ModelUsagePolicyEnqueuer interface {
	EnqueueAfterCommit(ctx context.Context, operand worker.Operand) error
}

type CreateModelUsagePolicyParams struct {
	MaxLimitUSD   float64
	ResetDuration string
}

type ModelUsagePolicyService interface {
	InternalCreate(
		ctx context.Context,
		orgID string,
		params CreateModelUsagePolicyParams,
	) (*models.ModelUsagePolicy, error)
}

type ModelUsagePolicyServiceSpec struct {
	AIGatewayEnabled bool
	PoliciesStore    stores.ModelUsagePolicyStore
	AtomicExecutor   stores.AtomicExecutor
	Enqueuer         ModelUsagePolicyEnqueuer
}

type modelUsagePolicyService struct {
	aiGatewayEnabled bool
	policiesStore    stores.ModelUsagePolicyStore
	atomicExecutor   stores.AtomicExecutor
	enqueuer         ModelUsagePolicyEnqueuer
}

func NewModelUsagePolicyService(spec ModelUsagePolicyServiceSpec) ModelUsagePolicyService {
	return &modelUsagePolicyService{
		aiGatewayEnabled: spec.AIGatewayEnabled,
		policiesStore:    spec.PoliciesStore,
		atomicExecutor:   spec.AtomicExecutor,
		enqueuer:         spec.Enqueuer,
	}
}

func (s *modelUsagePolicyService) InternalCreate(
	ctx context.Context,
	orgID string,
	params CreateModelUsagePolicyParams,
) (*models.ModelUsagePolicy, error) {
	params.ResetDuration = strings.TrimSpace(params.ResetDuration)
	if err := validateModelUsagePolicy(orgID, params); err != nil {
		return nil, err
	}

	policy := &models.ModelUsagePolicy{
		OrgID:         orgID,
		MaxLimitUSD:   params.MaxLimitUSD,
		ResetDuration: params.ResetDuration,
		Generation:    1,
	}
	if s.aiGatewayEnabled {
		meta.SetStatusCondition(&policy.Status.Conditions, metav1.Condition{
			Type:               models.ModelUsagePolicyGatewaySyncedCondition,
			Status:             metav1.ConditionFalse,
			ObservedGeneration: policy.Generation,
			Reason:             models.ModelUsagePolicyReasonSyncPending,
			Message:            "Model usage policy requires gateway synchronization.",
		})
	}

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.policiesStore.Create(txCtx, policy); err != nil {
			return err
		}
		return s.enqueueSynchronization(txCtx, policy.ID)
	})
	if err != nil {
		return nil, err
	}

	return policy, nil
}

func validateModelUsagePolicy(orgID string, params CreateModelUsagePolicyParams) error {
	switch {
	case strings.TrimSpace(orgID) == "":
		return apperrors.InvalidRequest("Organisation ID is required.")
	case math.IsNaN(params.MaxLimitUSD), math.IsInf(params.MaxLimitUSD, 0), params.MaxLimitUSD < 0:
		return apperrors.InvalidRequest("Model usage limit must be a finite, nonnegative USD amount.")
	case !validModelUsageResetDuration(params.ResetDuration):
		return apperrors.InvalidRequest("Model usage reset duration must be a valid positive duration.")
	default:
		return nil
	}
}

func validModelUsageResetDuration(value string) bool {
	if value == "" {
		return false
	}

	multiplier := time.Duration(1)
	switch value[len(value)-1] {
	case 'd':
		multiplier = 24
	case 'w':
		multiplier = 24 * 7
	case 'M':
		multiplier = 24 * 30
	case 'Q':
		multiplier = 24 * 90
	case 'Y':
		multiplier = 24 * 365
	}
	if multiplier != 1 {
		value = value[:len(value)-1] + "h"
	}

	duration, err := time.ParseDuration(value)
	return err == nil && duration > 0 && duration <= time.Duration(math.MaxInt64)/multiplier
}

func (s *modelUsagePolicyService) enqueueSynchronization(ctx context.Context, policyID string) error {
	if s.aiGatewayEnabled {
		return s.enqueuer.EnqueueAfterCommit(ctx, modelusagepolicy.ModelUsagePolicyOperand{ID: policyID})
	}
	return nil
}
