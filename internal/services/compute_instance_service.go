package services

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/worker/computeinstance"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const supervisorTokenSecretKey = "token"

type ComputeInstanceEnqueuer interface {
	EnqueueAfterCommit(ctx context.Context, operand worker.Operand) error
}

type ComputeInstanceService interface {
	InternalMarkForDeletionIfStillIdle(
		ctx context.Context,
		instanceID string,
		observedIdleSince time.Time,
	) (bool, error)
	InternalClaimForRun(ctx context.Context, instanceID string, runID string) error
	InternalReleaseFromRun(ctx context.Context, instanceID string, runID string) error
	CreateAndAssociateWithSession(
		ctx context.Context,
		sessionID string,
		startupMode models.ComputeInstanceStartupMode,
	) (*models.ComputeInstance, error)
	InternalRecordProviderResourceID(ctx context.Context, instanceID string, providerResourceID string) error
	InternalRecordStarting(ctx context.Context, instanceID string) error
	InternalRecordReady(ctx context.Context, instanceID string) error
	InternalRecordStopped(ctx context.Context, instanceID string) error
	InternalRecordDeleting(ctx context.Context, instanceID string) error
	InternalRecordGone(ctx context.Context, instanceID string) error
}

type ComputeInstanceServiceSpec struct {
	SecretService        SecretService
	OrganisationResolver auth.OrganisationResolver
	ComputeInstanceStore stores.ComputeInstanceStore
	ComputeProviderStore stores.ComputeProviderStore
	SessionStore         stores.SessionStore
	AgentVersionStore    stores.AgentVersionStore
	AtomicExecutor       stores.AtomicExecutor
	Enqueuer             ComputeInstanceEnqueuer
}

type computeInstanceService struct {
	secrets              SecretService
	organisationResolver auth.OrganisationResolver
	instancesStore       stores.ComputeInstanceStore
	providersStore       stores.ComputeProviderStore
	sessionsStore        stores.SessionStore
	agentVersionsStore   stores.AgentVersionStore
	atomicExecutor       stores.AtomicExecutor
	enqueuer             ComputeInstanceEnqueuer
}

func NewComputeInstanceService(spec ComputeInstanceServiceSpec) ComputeInstanceService {
	return &computeInstanceService{
		secrets:              spec.SecretService,
		organisationResolver: spec.OrganisationResolver,
		instancesStore:       spec.ComputeInstanceStore,
		providersStore:       spec.ComputeProviderStore,
		sessionsStore:        spec.SessionStore,
		agentVersionsStore:   spec.AgentVersionStore,
		atomicExecutor:       spec.AtomicExecutor,
		enqueuer:             spec.Enqueuer,
	}
}

func (s *computeInstanceService) CreateAndAssociateWithSession(
	ctx context.Context,
	sessionID string,
	startupMode models.ComputeInstanceStartupMode,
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

		instance, err = s.createInstanceAndAssociateWithSession(txCtx, session, startupMode)
		if err != nil {
			return err
		}

		return s.enqueuer.EnqueueAfterCommit(txCtx, computeinstance.ComputeInstanceOperand{ID: instance.ID})
	})
	if err != nil {
		return nil, err
	}

	return instance, nil
}

func (s *computeInstanceService) createInstanceAndAssociateWithSession(
	ctx context.Context,
	session *models.Session,
	startupMode models.ComputeInstanceStartupMode,
) (*models.ComputeInstance, error) {
	version, err := s.agentVersionsStore.Get(ctx, session.AgentVersionID)
	if err != nil {
		return nil, err
	}

	provider, err := s.providersStore.Get(ctx, session.ComputeProviderID)
	if err != nil {
		return nil, err
	}

	if err := validateInstanceIdleTimeout(
		session.ComputeIdleTimeoutMinutes,
		provider.MaxLifetimeMinutes,
	); err != nil {
		return nil, err
	}

	tokenSecret, err := s.createSupervisorTokenSecret(ctx, session)
	if err != nil {
		return nil, err
	}

	instance, err := s.instancesStore.Create(ctx, &models.ComputeInstance{
		Spec: models.ComputeInstanceSpec{
			SupervisorToken: &models.SupervisorToken{
				SecretID:      tokenSecret.ID,
				SecretKeyName: supervisorTokenSecretKey,
			},
			StartupMode:          startupMode,
			SessionID:            session.ID,
			ProviderID:           provider.ID,
			EnvironmentVersionID: version.EnvironmentVersionID,
			MaxLifetimeMinutes:   provider.MaxLifetimeMinutes,
			IdleTimeoutMinutes:   session.ComputeIdleTimeoutMinutes,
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

func validateInstanceIdleTimeout(
	idleTimeoutMinutes *int32,
	maxLifetimeMinutes *int32,
) error {
	if idleTimeoutMinutes == nil || *idleTimeoutMinutes == 0 {
		return nil
	}

	if maxLifetimeMinutes != nil &&
		*idleTimeoutMinutes >= *maxLifetimeMinutes {
		return apperrors.InvalidRequest(
			"Session idle timeout must be less than the compute provider's maximum lifetime.",
		)
	}

	return nil
}

func (s *computeInstanceService) InternalRecordProviderResourceID(
	ctx context.Context,
	instanceID string,
	providerResourceID string,
) error {
	instance, err := s.instancesStore.Get(ctx, instanceID)
	if err != nil {
		return err
	}
	if instance.Status.ProviderResourceID == providerResourceID {
		return nil
	}

	instance.Status.ProviderResourceID = providerResourceID
	return s.instancesStore.UpdateStatus(ctx, instanceID, instance.Status)
}

func (s *computeInstanceService) InternalRecordStarting(ctx context.Context, instanceID string) error {
	return s.recordReadiness(ctx, instanceID, models.ComputeInstanceStarting, metav1.Condition{
		Type:    models.ComputeInstanceReadyCondition,
		Status:  metav1.ConditionFalse,
		Reason:  models.ComputeInstanceReasonStarting,
		Message: "The provider instance is starting.",
	})
}

func (s *computeInstanceService) InternalRecordReady(ctx context.Context, instanceID string) error {
	return s.recordReadiness(ctx, instanceID, models.ComputeInstanceReady, metav1.Condition{
		Type:    models.ComputeInstanceReadyCondition,
		Status:  metav1.ConditionTrue,
		Reason:  models.ComputeInstanceReasonRunning,
		Message: "The provider instance is running.",
	})
}

func (s *computeInstanceService) InternalRecordStopped(ctx context.Context, instanceID string) error {
	return s.recordReadiness(ctx, instanceID, models.ComputeInstanceFailed, metav1.Condition{
		Type:    models.ComputeInstanceReadyCondition,
		Status:  metav1.ConditionFalse,
		Reason:  models.ComputeInstanceReasonStopped,
		Message: "The provider instance has stopped.",
	})
}

func (s *computeInstanceService) InternalRecordDeleting(ctx context.Context, instanceID string) error {
	return s.recordReadiness(ctx, instanceID, models.ComputeInstanceDeleting, metav1.Condition{
		Type:    models.ComputeInstanceReadyCondition,
		Status:  metav1.ConditionFalse,
		Reason:  models.ComputeInstanceReasonDeleting,
		Message: "The provider instance is being deleted.",
	})
}

func (s *computeInstanceService) InternalRecordGone(ctx context.Context, instanceID string) error {
	return s.recordReadiness(ctx, instanceID, models.ComputeInstanceGone, metav1.Condition{
		Type:    models.ComputeInstanceReadyCondition,
		Status:  metav1.ConditionFalse,
		Reason:  models.ComputeInstanceReasonGone,
		Message: "The provider instance no longer exists.",
	})
}

func (s *computeInstanceService) recordReadiness(
	ctx context.Context,
	instanceID string,
	phase models.ComputeInstancePhase,
	condition metav1.Condition,
) error {
	instance, err := s.instancesStore.Get(ctx, instanceID)
	if err != nil {
		return err
	}

	phaseChanged := instance.Status.Phase != phase
	conditionChanged := meta.SetStatusCondition(&instance.Status.Conditions, condition)
	if !phaseChanged && !conditionChanged {
		return nil
	}

	instance.Status.Phase = phase
	return s.instancesStore.UpdateStatus(ctx, instanceID, instance.Status)
}

func (s *computeInstanceService) InternalClaimForRun(
	ctx context.Context,
	instanceID string,
	runID string,
) error {
	claimed, err := s.instancesStore.ClaimForRun(ctx, instanceID, runID)
	if err != nil {
		return err
	}
	if !claimed {
		return apperrors.ComputeInstanceUnavailable(instanceID)
	}
	return nil
}

func (s *computeInstanceService) InternalReleaseFromRun(
	ctx context.Context,
	instanceID string,
	runID string,
) error {
	return s.instancesStore.ReleaseFromRun(
		ctx,
		instanceID,
		runID,
		time.Now().UTC(),
	)
}

func (s *computeInstanceService) InternalMarkForDeletionIfStillIdle(
	ctx context.Context,
	instanceID string,
	observedIdleSince time.Time,
) (bool, error) {
	return s.instancesStore.MarkForDeletionIfStillIdle(
		ctx,
		instanceID,
		observedIdleSince,
		time.Now().UTC(),
	)
}

func (s *computeInstanceService) createSupervisorTokenSecret(
	ctx context.Context,
	session *models.Session,
) (*models.Secret, error) {
	organisationID, err := s.organisationResolver.OrganisationID(
		ctx,
		session.ProjectID,
	)
	if err != nil {
		return nil, err
	}

	return s.secrets.CreateInternal(
		ctx,
		&organisationID,
		"supervisor-token",
		models.SecretData{
			supervisorTokenSecretKey: rand.Text(),
		},
	)
}
