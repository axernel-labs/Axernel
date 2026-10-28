package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
)

type ComputeInstanceStoreSpec struct {
	SessionFactory db.SessionFactory
}

type computeInstanceStore struct {
	sessionFactory db.SessionFactory
}

func NewComputeInstanceStore(spec ComputeInstanceStoreSpec) stores.ComputeInstanceStore {
	return &computeInstanceStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *computeInstanceStore) Create(
	ctx context.Context,
	instance *models.ComputeInstance,
) (*models.ComputeInstance, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(instance).Error; err != nil {
		return nil, translateDatabaseError("create compute instance", err)
	}

	return instance, nil
}

func (s *computeInstanceStore) Get(
	ctx context.Context,
	instanceID string,
) (*models.ComputeInstance, error) {
	database := s.sessionFactory.New(ctx)

	var instance models.ComputeInstance
	err := database.Where("id = ?", instanceID).First(&instance).Error
	if err != nil {
		return nil, translateDatabaseError("get compute instance", err)
	}

	return &instance, nil
}

func (s *computeInstanceStore) UpdateStatus(
	ctx context.Context,
	instanceID string,
	status models.ComputeInstanceStatus,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.ComputeInstance{}).
		Where("id = ?", instanceID).
		Select("Status").
		Updates(&models.ComputeInstance{Status: status})
	if result.Error != nil {
		return translateDatabaseError("update compute instance status", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update compute instance status", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *computeInstanceStore) ListReconcilableIDs(ctx context.Context) ([]string, error) {
	database := s.sessionFactory.New(ctx)

	activePhases := []models.ComputeInstancePhase{
		models.ComputeInstancePending,
		models.ComputeInstanceStarting,
		models.ComputeInstanceReady,
		models.ComputeInstanceDeleting,
	}

	var instanceIDs []string
	err := database.Model(&models.ComputeInstance{}).
		Where("status->>'phase' <> ?", models.ComputeInstanceGone).
		Where("(status->>'phase' IN ? OR deletion_timestamp IS NOT NULL)", activePhases).
		Order("id").
		Pluck("id", &instanceIDs).
		Error
	if err != nil {
		return nil, translateDatabaseError("list reconcilable compute instances", err)
	}
	return instanceIDs, nil
}
