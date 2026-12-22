package services

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"time"

	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/db"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/internal/worker/computeinstance"
	runworker "github.com/axernel-labs/axernel/internal/worker/run"
	"github.com/axernel-labs/axernel/pkg/compute"
	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/axernel-labs/axernel/pkg/worker"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const supervisorTokenSecretKey = "token"

type SessionRunEnqueuer interface {
	InternalEnqueueUnfinishedForSession(ctx context.Context, sessionID string) error
}

type ComputeInstanceEnqueuer interface {
	EnqueueAfterCommit(ctx context.Context, operand worker.Operand) error
}

type ComputeInstanceService interface {
	InternalRecordCheckpointRestored(ctx context.Context, instanceID string, checkpointRunID string) error
	InternalRecordSessionAttachmentsStaged(ctx context.Context, instanceID string) error
	InternalClearRunClaim(ctx context.Context, instanceID string) error
	InternalRequestDeletion(ctx context.Context, instanceID string, runID string) error
	InternalRequestDeletionIfUnclaimed(ctx context.Context, instanceID string) error
	InternalRecordProviderInspectionFailure(ctx context.Context, instanceID string) error
	InternalRecordProviderObservation(
		ctx context.Context,
		instanceID string,
		observation compute.Instance,
	) (changed bool, err error)
	InternalMarkForDeletionIfStillIdle(
		ctx context.Context,
		instanceID string,
		observedIdleSince time.Time,
	) (bool, error)
	InternalClaimForRun(ctx context.Context, instanceID string, runID string) error
	InternalReleaseFromRun(ctx context.Context, instanceID string, runID string) error
	CreateAndAssociateWithSession(
		ctx context.Context,
		input runworker.CreateComputeInstanceInput,
	) (*models.ComputeInstance, error)
	CreateReplacementAndAssociateWithSession(
		ctx context.Context,
		expectedInstanceID string,
		input runworker.CreateComputeInstanceInput,
	) (*models.ComputeInstance, error)
	InternalRecordDeleting(ctx context.Context, instanceID string) error
}

type ComputeInstanceServiceSpec struct {
	RunEnqueuer          SessionRunEnqueuer
	Logger               logger.Logger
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
	runEnqueuer          SessionRunEnqueuer
	logger               logger.Logger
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
		runEnqueuer:          spec.RunEnqueuer,
		logger:               spec.Logger,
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
	input runworker.CreateComputeInstanceInput,
) (*models.ComputeInstance, error) {
	var instance *models.ComputeInstance

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		session, err := s.sessionsStore.GetForUpdate(txCtx, input.SessionID)
		if err != nil {
			return err
		}

		if session.Status.CurrentComputeInstanceID != nil {
			return &apperrors.Error{
				Code:    apperrors.CodeAlreadyExists,
				Message: "Session already has a current compute instance.",
			}
		}

		instance, err = s.createInstanceAndAssociateWithSession(txCtx, session, input)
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

func (s *computeInstanceService) CreateReplacementAndAssociateWithSession(
	ctx context.Context,
	expectedInstanceID string,
	input runworker.CreateComputeInstanceInput,
) (*models.ComputeInstance, error) {
	var replacement *models.ComputeInstance

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		session, err := s.sessionsStore.GetForUpdate(txCtx, input.SessionID)
		if err != nil {
			return err
		}

		currentInstanceID := session.Status.CurrentComputeInstanceID
		if currentInstanceID == nil || *currentInstanceID != expectedInstanceID {
			return apperrors.SessionComputeInstanceMismatch(session.ID)
		}

		replacement, err = s.createInstanceAndAssociateWithSession(txCtx, session, input)
		if err != nil {
			return err
		}

		return s.enqueuer.EnqueueAfterCommit(
			txCtx,
			computeinstance.ComputeInstanceOperand{ID: replacement.ID},
		)
	})
	if err != nil {
		return nil, err
	}

	return replacement, nil
}

func (s *computeInstanceService) createInstanceAndAssociateWithSession(
	ctx context.Context,
	session *models.Session,
	input runworker.CreateComputeInstanceInput,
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
			StartupMode:          input.StartupMode,
			CheckpointRestore:    input.CheckpointRestore,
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
	// The old conversation went with the old sandbox, so forget its ID.
	// A restored sandbox gets its ID from the checkpoint instead.
	if err := s.sessionsStore.ClearRunnerSessionID(ctx, session.ID); err != nil {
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

func (s *computeInstanceService) InternalRecordDeleting(ctx context.Context, instanceID string) error {
	return s.recordReadiness(ctx, instanceID, models.ComputeInstanceDeleting, metav1.Condition{
		Type:    models.ComputeInstanceReadyCondition,
		Status:  metav1.ConditionFalse,
		Reason:  models.ComputeInstanceReasonDeleting,
		Message: "The provider instance is being deleted.",
	})
}

func (s *computeInstanceService) recordReadiness(
	ctx context.Context,
	instanceID string,
	phase models.ComputeInstancePhase,
	condition metav1.Condition,
) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		instance, err := s.instancesStore.GetForUpdate(txCtx, instanceID)
		if err != nil {
			return err
		}

		phaseChanged := instance.Status.Phase != phase
		conditionChanged := meta.SetStatusCondition(&instance.Status.Conditions, condition)
		if !phaseChanged && !conditionChanged {
			return nil
		}

		instance.Status.Phase = phase
		return s.recordStatusAndNotifyRuns(txCtx, instance, instance.Status)
	})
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

func (s *computeInstanceService) InternalClearRunClaim(ctx context.Context, instanceID string) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		instance, err := s.instancesStore.Get(txCtx, instanceID)
		if err != nil {
			return err
		}
		cleared, err := s.instancesStore.ClearRunClaim(txCtx, instanceID)
		if err != nil {
			return err
		}
		if cleared {
			s.enqueueSessionRunsAfterCommit(txCtx, instance.Spec.SessionID)
		}
		return nil
	})
}

func (s *computeInstanceService) InternalReleaseFromRun(
	ctx context.Context,
	instanceID string,
	runID string,
) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		instance, err := s.instancesStore.Get(txCtx, instanceID)
		if err != nil {
			return err
		}
		released, err := s.instancesStore.ReleaseFromRun(txCtx, instanceID, runID, time.Now().UTC())
		if err != nil {
			return err
		}
		if released {
			s.enqueueSessionRunsAfterCommit(txCtx, instance.Spec.SessionID)
		}
		return nil
	})
}

func (s *computeInstanceService) InternalRequestDeletion(
	ctx context.Context,
	instanceID string,
	runID string,
) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		instance, err := s.instancesStore.Get(txCtx, instanceID)
		if err != nil {
			return err
		}
		accepted, err := s.instancesStore.MarkForDeletionIfUnclaimedOrOwnedByRun(
			txCtx,
			instanceID,
			runID,
			time.Now().UTC(),
		)
		if err != nil {
			return err
		}
		if !accepted {
			if _, err := s.instancesStore.Get(txCtx, instanceID); err != nil {
				return err
			}
			return apperrors.ComputeInstanceClaimMismatch(instanceID, runID)
		}

		if instance.DeletionTimestamp == nil {
			s.enqueueSessionRunsAfterCommit(txCtx, instance.Spec.SessionID)
		}
		return s.enqueuer.EnqueueAfterCommit(
			txCtx,
			computeinstance.ComputeInstanceOperand{ID: instanceID},
		)
	})
}

func (s *computeInstanceService) InternalRequestDeletionIfUnclaimed(ctx context.Context, instanceID string) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		accepted, err := s.instancesStore.MarkForDeletionIfUnclaimed(txCtx, instanceID, time.Now().UTC())
		if err != nil {
			return err
		}
		if !accepted {
			if _, err := s.instancesStore.Get(txCtx, instanceID); err != nil {
				return err
			}
			return fmt.Errorf("compute instance %s is claimed by a run", instanceID)
		}
		return s.enqueuer.EnqueueAfterCommit(txCtx, computeinstance.ComputeInstanceOperand{ID: instanceID})
	})
}

func (s *computeInstanceService) InternalMarkForDeletionIfStillIdle(
	ctx context.Context,
	instanceID string,
	observedIdleSince time.Time,
) (bool, error) {
	marked := false
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		marked, err = s.instancesStore.MarkForDeletionIfStillIdle(
			txCtx, instanceID, observedIdleSince, time.Now().UTC(),
		)
		if err != nil || !marked {
			return err
		}
		instance, err := s.instancesStore.Get(txCtx, instanceID)
		if err != nil {
			return err
		}
		s.enqueueSessionRunsAfterCommit(txCtx, instance.Spec.SessionID)
		return nil
	})
	return marked, err
}

func (s *computeInstanceService) createSupervisorTokenSecret(
	ctx context.Context,
	session *models.Session,
) (*models.OrganisationSecret, error) {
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

func (s *computeInstanceService) InternalRecordProviderObservation(
	ctx context.Context,
	instanceID string,
	observation compute.Instance,
) (bool, error) {
	phase, condition, err := providerReadiness(observation.State)
	if err != nil {
		return false, err
	}

	var recorded bool
	err = s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		instance, err := s.instancesStore.GetForUpdate(txCtx, instanceID)
		if err != nil {
			return err
		}

		status := instance.Status
		changed := false

		if observation.ProviderResourceID != "" &&
			status.ProviderResourceID != observation.ProviderResourceID {
			status.ProviderResourceID = observation.ProviderResourceID
			changed = true
		}

		if status.Phase != phase {
			status.Phase = phase
			changed = true
		}

		if meta.SetStatusCondition(&status.Conditions, condition) {
			changed = true
		}

		if !changed {
			return nil
		}

		if err := s.recordStatusAndNotifyRuns(txCtx, instance, status); err != nil {
			return err
		}

		recorded = true
		return nil
	})
	return recorded, err
}

func providerReadiness(
	state compute.InstanceState,
) (models.ComputeInstancePhase, metav1.Condition, error) {
	condition := metav1.Condition{
		Type:   models.ComputeInstanceReadyCondition,
		Status: metav1.ConditionFalse,
	}

	switch state {
	case compute.InstanceStarting:
		condition.Reason = models.ComputeInstanceReasonStarting
		condition.Message = "The provider instance is starting."
		return models.ComputeInstanceStarting, condition, nil

	case compute.InstanceRunning:
		condition.Status = metav1.ConditionTrue
		condition.Reason = models.ComputeInstanceReasonRunning
		condition.Message = "The provider instance is running."
		return models.ComputeInstanceReady, condition, nil

	case compute.InstanceStopped:
		condition.Reason = models.ComputeInstanceReasonStopped
		condition.Message = "The provider instance has stopped."
		return models.ComputeInstanceFailed, condition, nil

	case compute.InstanceAbsent:
		condition.Reason = models.ComputeInstanceReasonGone
		condition.Message = "The provider instance no longer exists."
		return models.ComputeInstanceGone, condition, nil

	default:
		return "", metav1.Condition{}, fmt.Errorf(
			"unsupported compute instance state %q",
			state,
		)
	}
}

func (s *computeInstanceService) InternalRecordProviderInspectionFailure(
	ctx context.Context,
	instanceID string,
) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		instance, err := s.instancesStore.GetForUpdate(txCtx, instanceID)
		if err != nil {
			return err
		}

		condition := metav1.Condition{
			Type:    models.ComputeInstanceReadyCondition,
			Status:  metav1.ConditionUnknown,
			Reason:  models.ComputeInstanceReasonInspectionFailed,
			Message: "Unable to inspect the provider instance.",
		}

		status := instance.Status
		phaseChanged := false

		if instance.DeletionTimestamp != nil {
			condition.Status = metav1.ConditionFalse
			condition.Message = "Deletion is requested, but provider state could not be inspected."

			if status.Phase != models.ComputeInstanceGone {
				phaseChanged = status.Phase != models.ComputeInstanceDeleting
				status.Phase = models.ComputeInstanceDeleting
			}
		}

		conditionChanged := meta.SetStatusCondition(&status.Conditions, condition)
		if !phaseChanged && !conditionChanged {
			return nil
		}

		return s.recordStatusAndNotifyRuns(txCtx, instance, status)
	})
}

func (s *computeInstanceService) recordStatusAndNotifyRuns(
	ctx context.Context,
	instance *models.ComputeInstance,
	status models.ComputeInstanceStatus,
) error {
	if err := s.instancesStore.UpdateStatus(ctx, instance.ID, status); err != nil {
		return err
	}
	s.enqueueSessionRunsAfterCommit(ctx, instance.Spec.SessionID)
	return nil
}

func (s *computeInstanceService) enqueueSessionRunsAfterCommit(ctx context.Context, sessionID string) {
	db.OnPostCommit(ctx, func() {
		notificationCtx := db.CtxWithTransaction(ctx, nil)
		if err := s.runEnqueuer.InternalEnqueueUnfinishedForSession(notificationCtx, sessionID); err != nil {
			s.logger.WithField("session_id", sessionID).Error(
				notificationCtx, "enqueue session runs after compute change failed: %v", err,
			)
		}
	})
}

func (s *computeInstanceService) InternalRecordCheckpointRestored(
	ctx context.Context,
	instanceID string,
	checkpointRunID string,
) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		instance, err := s.instancesStore.GetForUpdate(txCtx, instanceID)
		if err != nil {
			return err
		}
		status := instance.Status
		if status.RestoredCheckpointRunID != nil &&
			*status.RestoredCheckpointRunID == checkpointRunID &&
			meta.IsStatusConditionTrue(status.Conditions, models.ComputeInstanceCheckpointRestoredCondition) {
			return nil
		}
		status.Conditions = slices.Clone(status.Conditions)
		status.RestoredCheckpointRunID = &checkpointRunID
		meta.SetStatusCondition(&status.Conditions, metav1.Condition{
			Type:    models.ComputeInstanceCheckpointRestoredCondition,
			Status:  metav1.ConditionTrue,
			Reason:  models.ComputeInstanceReasonRestoreCompleted,
			Message: "The pinned checkpoint was restored.",
		})
		return s.instancesStore.UpdateStatus(txCtx, instance.ID, status)
	})
}

func (s *computeInstanceService) InternalRecordSessionAttachmentsStaged(ctx context.Context, instanceID string) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		instance, err := s.instancesStore.GetForUpdate(txCtx, instanceID)
		if err != nil {
			return err
		}
		status := instance.Status
		if status.SessionAttachmentsStaged() {
			return nil
		}
		status.Conditions = slices.Clone(status.Conditions)
		meta.SetStatusCondition(&status.Conditions, metav1.Condition{
			Type:    models.ComputeInstanceSessionAttachmentsStagedCondition,
			Status:  metav1.ConditionTrue,
			Reason:  models.ComputeInstanceReasonUploadCompleted,
			Message: "The session attachments were uploaded.",
		})
		return s.instancesStore.UpdateStatus(txCtx, instance.ID, status)
	})
}
