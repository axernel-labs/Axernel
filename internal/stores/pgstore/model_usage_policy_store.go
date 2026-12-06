package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ModelUsagePolicyStoreSpec struct {
	SessionFactory db.SessionFactory
}

type modelUsagePolicyStore struct {
	sessionFactory db.SessionFactory
}

func NewModelUsagePolicyStore(spec ModelUsagePolicyStoreSpec) stores.ModelUsagePolicyStore {
	return &modelUsagePolicyStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *modelUsagePolicyStore) ListUnsynchronizedIDs(
	ctx context.Context,
) ([]string, error) {
	database := s.sessionFactory.New(ctx)

	synchronizedCondition := database.
		Table(`
			jsonb_array_elements(
				COALESCE(model_usage_policies.status->'conditions', '[]'::jsonb)
			) AS condition
		`).
		Select("1").
		Where(
			"condition->>'type' = ?",
			models.ModelUsagePolicyGatewaySyncedCondition,
		).
		Where("condition->>'status' = ?", metav1.ConditionTrue).
		Where(
			"condition->>'observedGeneration' = model_usage_policies.generation::text",
		)

	var policyIDs []string
	err := database.
		Model(&models.ModelUsagePolicy{}).
		Where("NOT EXISTS (?)", synchronizedCondition).
		Order("id ASC").
		Pluck("id", &policyIDs).
		Error
	if err != nil {
		return nil, translateDatabaseError(
			"list unsynchronized model usage policies",
			err,
		)
	}

	return policyIDs, nil
}

func (s *modelUsagePolicyStore) RecordGatewaySyncStatus(
	ctx context.Context,
	policyID string,
	generation int64,
	status models.ModelUsagePolicyStatus,
) (bool, error) {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.ModelUsagePolicy{}).
		Where("id = ? AND generation = ?", policyID, generation).
		Select("Status").
		Updates(&models.ModelUsagePolicy{Status: status})
	if result.Error != nil {
		return false, translateDatabaseError(
			"update model usage policy synchronization status",
			result.Error,
		)
	}

	return result.RowsAffected > 0, nil
}

func (s *modelUsagePolicyStore) Create(ctx context.Context, policy *models.ModelUsagePolicy) error {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(policy).Error; err != nil {
		return translateDatabaseError("create model usage policy", err)
	}

	return nil
}

func (s *modelUsagePolicyStore) UpdateLimitsAndStatus(ctx context.Context, policy *models.ModelUsagePolicy) error {
	database := s.sessionFactory.New(ctx)

	err := database.
		Model(policy).
		Select("MaxLimitUSD", "ResetDuration", "Generation", "Status").
		Updates(policy).
		Error
	if err != nil {
		return translateDatabaseError("update model usage policy limits and status", err)
	}

	return nil
}

func (s *modelUsagePolicyStore) GetForOrganisation(
	ctx context.Context,
	orgID string,
) (*models.ModelUsagePolicy, error) {
	database := s.sessionFactory.New(ctx)

	var policy models.ModelUsagePolicy
	err := database.
		Where("org_id = ?", orgID).
		First(&policy).
		Error
	if err != nil {
		return nil, translateDatabaseError("get organisation model usage policy", err)
	}

	return &policy, nil
}

func (s *modelUsagePolicyStore) Get(ctx context.Context, policyID string) (*models.ModelUsagePolicy, error) {
	database := s.sessionFactory.New(ctx)

	var policy models.ModelUsagePolicy
	if err := database.First(&policy, "id = ?", policyID).Error; err != nil {
		return nil, translateDatabaseError("get model usage policy", err)
	}

	return &policy, nil
}
