package services

import (
	"context"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type ComputeInstanceService interface {
	Create(ctx context.Context, sessionID string) (*models.ComputeInstance, error)
}

type ComputeInstanceServiceSpec struct {
	ComputeInstanceStore stores.ComputeInstanceStore
	SessionStore         stores.SessionStore
	AgentVersionStore    stores.AgentVersionStore
	AtomicExecutor       stores.AtomicExecutor
}

type computeInstanceService struct {
	instancesStore     stores.ComputeInstanceStore
	sessionsStore      stores.SessionStore
	agentVersionsStore stores.AgentVersionStore
	atomicExecutor     stores.AtomicExecutor
}

func NewComputeInstanceService(spec ComputeInstanceServiceSpec) ComputeInstanceService {
	return &computeInstanceService{
		instancesStore:     spec.ComputeInstanceStore,
		sessionsStore:      spec.SessionStore,
		agentVersionsStore: spec.AgentVersionStore,
		atomicExecutor:     spec.AtomicExecutor,
	}
}

func (s *computeInstanceService) Create(
	ctx context.Context,
	sessionID string,
) (*models.ComputeInstance, error) {
	var instance *models.ComputeInstance

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		session, err := s.sessionsStore.Get(txCtx, sessionID)
		if err != nil {
			return err
		}

		if session.Status.CurrentComputeInstanceID != nil {
			return &apperrors.Error{
				Code:    apperrors.CodeAlreadyExists,
				Message: "Session already has a current compute instance.",
			}
		}

		instance, err = s.createInstance(txCtx, session)
		return err
	})
	if err != nil {
		return nil, err
	}

	return instance, nil
}

func (s *computeInstanceService) createInstance(
	ctx context.Context,
	session *models.Session,
) (*models.ComputeInstance, error) {
	version, err := s.agentVersionsStore.Get(ctx, session.AgentVersionID)
	if err != nil {
		return nil, err
	}

	instance, err := s.instancesStore.Create(ctx, &models.ComputeInstance{
		Spec: models.ComputeInstanceSpec{
			SessionID:            session.ID,
			ProviderID:           session.ComputeProviderID,
			EnvironmentVersionID: version.EnvironmentVersionID,
		},
		Status: models.ComputeInstanceStatus{
			Phase: models.ComputeInstancePending,
		},
	})
	if err != nil {
		return nil, err
	}

	if err := s.sessionsStore.SetCurrentComputeInstance(ctx, session.ID, instance.ID); err != nil {
		return nil, err
	}

	return instance, nil
}
