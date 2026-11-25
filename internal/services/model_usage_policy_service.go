package services

import (
	"context"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
	"github.com/Stackdome/Axernel-Strands/internal/worker/modelusagepolicy"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ModelUsagePolicyEnqueuer interface {
	EnqueueAfterCommit(ctx context.Context, operand worker.Operand) error
}

type SetModelUsagePolicyParams struct {
	MaxLimitUSD   float64
	ResetDuration string
}

type ModelUsagePolicyService interface {
	InternalSetForOrganisation(
		ctx context.Context,
		orgID string,
		params SetModelUsagePolicyParams,
	) (*models.ModelUsagePolicy, error)
}

type ModelUsagePolicyServiceSpec struct {
	GatewayEnabled bool
	PoliciesStore  stores.ModelUsagePolicyStore
	Validator      validator.ModelUsagePolicyValidator
	AtomicExecutor stores.AtomicExecutor
	Enqueuer       ModelUsagePolicyEnqueuer
}

type modelUsagePolicyService struct {
	gatewayEnabled bool
	policiesStore  stores.ModelUsagePolicyStore
	validator      validator.ModelUsagePolicyValidator
	atomicExecutor stores.AtomicExecutor
	enqueuer       ModelUsagePolicyEnqueuer
}

func NewModelUsagePolicyService(spec ModelUsagePolicyServiceSpec) ModelUsagePolicyService {
	return &modelUsagePolicyService{
		gatewayEnabled: spec.GatewayEnabled,
		policiesStore:  spec.PoliciesStore,
		validator:      spec.Validator,
		atomicExecutor: spec.AtomicExecutor,
		enqueuer:       spec.Enqueuer,
	}
}

func (s *modelUsagePolicyService) InternalSetForOrganisation(
	ctx context.Context,
	orgID string,
	params SetModelUsagePolicyParams,
) (*models.ModelUsagePolicy, error) {
	var policy *models.ModelUsagePolicy
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		existing, err := s.policiesStore.GetForOrganisation(txCtx, orgID)
		switch {
		case apperrors.IsNotFound(err):
			policy, err = s.createPolicy(txCtx, orgID, params)
			return err
		case err != nil:
			return err
		default:
			policy, err = s.updatePolicyLimits(txCtx, existing, params)
			return err
		}
	})
	if err != nil {
		return nil, err
	}
	return policy, nil
}

func (s *modelUsagePolicyService) createPolicy(
	ctx context.Context,
	orgID string,
	params SetModelUsagePolicyParams,
) (*models.ModelUsagePolicy, error) {
	policy := &models.ModelUsagePolicy{
		OrgID:         orgID,
		MaxLimitUSD:   params.MaxLimitUSD,
		ResetDuration: strings.TrimSpace(params.ResetDuration),
		Generation:    1,
	}
	if err := s.validator.Validate(*policy); err != nil {
		return nil, err
	}
	s.markSyncPending(policy)

	if err := s.policiesStore.Create(ctx, policy); err != nil {
		return nil, err
	}
	if err := s.enqueueSynchronization(ctx, policy.ID); err != nil {
		return nil, err
	}
	return policy, nil
}

func (s *modelUsagePolicyService) updatePolicyLimits(
	ctx context.Context,
	policy *models.ModelUsagePolicy,
	params SetModelUsagePolicyParams,
) (*models.ModelUsagePolicy, error) {
	resetDuration := strings.TrimSpace(params.ResetDuration)
	if policy.MaxLimitUSD == params.MaxLimitUSD && policy.ResetDuration == resetDuration {
		return policy, nil
	}

	policy.MaxLimitUSD = params.MaxLimitUSD
	policy.ResetDuration = resetDuration
	policy.Generation++
	if err := s.validator.Validate(*policy); err != nil {
		return nil, err
	}
	s.markSyncPending(policy)

	if err := s.policiesStore.UpdateLimitsAndStatus(ctx, policy); err != nil {
		return nil, err
	}
	if err := s.enqueueSynchronization(ctx, policy.ID); err != nil {
		return nil, err
	}
	return policy, nil
}

func (s *modelUsagePolicyService) markSyncPending(policy *models.ModelUsagePolicy) {
	if !s.gatewayEnabled {
		return
	}
	meta.SetStatusCondition(&policy.Status.Conditions, metav1.Condition{
		Type:               models.ModelUsagePolicyGatewaySyncedCondition,
		Status:             metav1.ConditionFalse,
		ObservedGeneration: policy.Generation,
		Reason:             models.ModelUsagePolicyReasonSyncPending,
		Message:            "Model usage policy requires gateway synchronization.",
	})
}

func (s *modelUsagePolicyService) enqueueSynchronization(ctx context.Context, policyID string) error {
	if s.gatewayEnabled {
		return s.enqueuer.EnqueueAfterCommit(ctx, modelusagepolicy.ModelUsagePolicyOperand{ID: policyID})
	}
	return nil
}
