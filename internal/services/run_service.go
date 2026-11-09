package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
	runworker "github.com/Stackdome/Axernel-Strands/internal/worker/run"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type CreateRunInput struct {
	IdempotencyKey string          `json:"-"`
	Input          models.RunInput `json:"input"`
	TimeoutMinutes *int32          `json:"timeoutMinutes,omitempty"`
}

type RunEnqueuer interface {
	Enqueue(operand worker.Operand) error
}

type RunService interface {
	InternalRecordCompleted(ctx context.Context, runID string) error
	InternalRecordCheckpointPublished(ctx context.Context, runID string, checkpoint models.RunCheckpoint) error
	InternalRecordArtifactsPublished(ctx context.Context, runID string, artifacts []models.RunArtifact) error
	InternalRecordComputeCondition(
		ctx context.Context,
		runID string,
		condition metav1.Condition,
	) (changed bool, err error)
	InternalRecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error
	InternalRecordExecutionCompleted(ctx context.Context, runID string, submission models.RunSubmission) error
	InternalRecordFailure(ctx context.Context, runID string, failure models.RunFailure) (bool, error)
	InternalEnqueueUnfinishedForSession(ctx context.Context, sessionID string) error
	InternalRecordComputeInstance(
		ctx context.Context,
		runID string,
		computeInstanceID string,
	) error
	Create(
		ctx context.Context,
		projectID string,
		sessionID string,
		input CreateRunInput,
	) (run *models.Run, created bool, err error)
	Get(
		ctx context.Context,
		projectID string,
		sessionID string,
		runID string,
	) (*models.Run, error)
}

type RunServiceSpec struct {
	Logger            logger.Logger
	Enqueuer          RunEnqueuer
	PermissionService auth.PermissionService
	RunStore          stores.RunStore
	SessionStore      stores.SessionStore
	AgentVersionStore stores.AgentVersionStore
	Validator         validator.RunValidator
	AtomicExecutor    stores.AtomicExecutor
}

type runService struct {
	logger             logger.Logger
	enqueuer           RunEnqueuer
	permissions        auth.PermissionService
	runsStore          stores.RunStore
	sessionsStore      stores.SessionStore
	agentVersionsStore stores.AgentVersionStore
	validator          validator.RunValidator
	atomicExecutor     stores.AtomicExecutor
}

func NewRunService(spec RunServiceSpec) RunService {
	return &runService{
		logger:             spec.Logger,
		enqueuer:           spec.Enqueuer,
		permissions:        spec.PermissionService,
		runsStore:          spec.RunStore,
		sessionsStore:      spec.SessionStore,
		agentVersionsStore: spec.AgentVersionStore,
		validator:          spec.Validator,
		atomicExecutor:     spec.AtomicExecutor,
	}
}

func (s *runService) Create(
	ctx context.Context,
	projectID string,
	sessionID string,
	input CreateRunInput,
) (run *models.Run, created bool, err error) {
	requestHash, err := hashRunRequest(input)
	if err != nil {
		return nil, false, err
	}

	err = s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		session, err := s.sessionsStore.GetForUpdate(txCtx, sessionID)
		if err != nil {
			return err
		}

		if session.ProjectID != projectID {
			return apperrors.NotFound("Session not found.")
		}

		if err := s.permissions.Check(
			txCtx,
			auth.ProjectScope(session.ProjectID),
			auth.ResourceRuns,
			"",
			auth.ActionCreate,
		); err != nil {
			return err
		}

		existing, err := s.findMatchingRun(txCtx, session.ID, input.IdempotencyKey, requestHash)
		if err != nil {
			return err
		}
		if existing != nil {
			run = existing
			s.enqueueRunAfterCommit(txCtx, run.ID)
			return nil
		}

		run, err = s.createPendingRun(txCtx, session, input, requestHash)
		if err != nil {
			return err
		}

		created = true
		s.enqueueRunAfterCommit(txCtx, run.ID)
		return nil
	})
	if err != nil {
		return nil, false, err
	}

	return run, created, nil
}

func (s *runService) enqueueRunAfterCommit(ctx context.Context, runID string) {
	db.OnPostCommit(ctx, func() {
		if err := s.enqueuer.Enqueue(runworker.RunOperand{ID: runID}); err != nil {
			s.logger.WithField("run_id", runID).Error(ctx, "enqueue committed run: %v", err)
		}
	})
}

func (s *runService) createPendingRun(
	ctx context.Context,
	session *models.Session,
	input CreateRunInput,
	requestHash string,
) (*models.Run, error) {
	unfinished, err := s.runsStore.HasUnfinishedRun(ctx, session.ID)
	if err != nil {
		return nil, err
	}
	if unfinished {
		return nil, &apperrors.Error{
			Code:    apperrors.CodeAlreadyExists,
			Message: "Session already has an unfinished run.",
		}
	}

	if err := s.validator.ValidateTimeoutMinutes(input.TimeoutMinutes); err != nil {
		return nil, err
	}

	version, err := s.agentVersionsStore.Get(ctx, session.AgentVersionID)
	if err != nil {
		return nil, err
	}

	if err := s.validator.ValidateCreateInput(
		ctx,
		session.ID,
		input.IdempotencyKey,
		input.Input,
		version.Spec.InputSchema,
	); err != nil {
		return nil, err
	}

	timeoutMinutes := version.Spec.Limits.TimeoutMinutes
	if input.TimeoutMinutes != nil {
		timeoutMinutes = *input.TimeoutMinutes
	}

	run, err := s.runsStore.Create(ctx, &models.Run{
		SessionID:      session.ID,
		IdempotencyKey: input.IdempotencyKey,
		RequestHash:    requestHash,
		Spec: models.RunSpec{
			Input:          input.Input,
			TimeoutMinutes: timeoutMinutes,
		},
		Status: models.RunStatus{
			Phase: models.RunPending,
		},
	})
	if err != nil {
		return nil, err
	}

	return run, nil
}

func (s *runService) Get(
	ctx context.Context,
	projectID string,
	sessionID string,
	runID string,
) (*models.Run, error) {
	run, err := s.runsStore.Get(ctx, runID)
	if err != nil {
		return nil, err
	}
	if run.SessionID != sessionID {
		return nil, apperrors.NotFound("Run not found.")
	}

	session, err := s.sessionsStore.Get(ctx, run.SessionID)
	if err != nil {
		return nil, err
	}

	if session.ProjectID != projectID {
		return nil, apperrors.NotFound("Run not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(session.ProjectID),
		auth.ResourceRuns,
		run.ID,
		auth.ActionRead,
	); err != nil {
		return nil, err
	}

	return run, nil
}

func (s *runService) findMatchingRun(
	ctx context.Context,
	sessionID string,
	idempotencyKey string,
	requestHash string,
) (*models.Run, error) {
	run, err := s.runsStore.GetByIdempotencyKey(ctx, sessionID, idempotencyKey)

	switch {
	case apperrors.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, err
	case run.RequestHash != requestHash:
		return nil, &apperrors.Error{
			Code:    apperrors.CodeAlreadyExists,
			Message: "Idempotency key was already used with different run input.",
		}
	default:
		return run, nil
	}
}

func hashRunRequest(input CreateRunInput) (string, error) {
	encoded, err := json.Marshal(input)
	if err != nil {
		return "", &apperrors.Error{
			Code:    apperrors.CodeInvalidRequest,
			Message: "Run input must contain valid JSON.",
			Cause:   err,
		}
	}

	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()

	var value any
	if err := decoder.Decode(&value); err != nil {
		return "", apperrors.Internal("Could not decode run input.", err)
	}

	normalized, err := json.Marshal(value)
	if err != nil {
		return "", apperrors.Internal("Could not normalize run input.", err)
	}

	digest := sha256.Sum256(normalized)
	return hex.EncodeToString(digest[:]), nil
}

func (s *runService) InternalRecordComputeInstance(
	ctx context.Context,
	runID string,
	computeInstanceID string,
) error {
	return s.runsStore.RecordComputeInstance(
		ctx,
		runID,
		computeInstanceID,
	)
}

func (s *runService) InternalEnqueueUnfinishedForSession(
	ctx context.Context,
	sessionID string,
) error {
	runIDs, err := s.runsStore.ListUnfinishedIDsForSession(ctx, sessionID)
	if err != nil {
		return err
	}

	var enqueueErr error
	for _, runID := range runIDs {
		err := s.enqueuer.Enqueue(runworker.RunOperand{ID: runID})
		if err != nil {
			enqueueErr = errors.Join(enqueueErr, fmt.Errorf(
				"enqueue run %s: %w",
				runID,
				err,
			))
		}
	}
	return enqueueErr
}

func (s *runService) InternalRecordComputeCondition(
	ctx context.Context,
	runID string,
	condition metav1.Condition,
) (bool, error) {
	return s.updateRunStatus(ctx, runID, func(status *models.RunStatus) {
		meta.SetStatusCondition(&status.Conditions, condition)
	})
}

func (s *runService) InternalRecordExecutionStarted(
	ctx context.Context,
	runID string,
	startedAt time.Time,
) error {
	_, err := s.updateRunStatus(ctx, runID, func(status *models.RunStatus) {
		if status.StartedAt == nil {
			status.StartedAt = &startedAt
		}

		meta.SetStatusCondition(&status.Conditions, metav1.Condition{
			Type:    models.RunExecutionStartedCondition,
			Status:  metav1.ConditionTrue,
			Reason:  models.RunReasonExecutionStarted,
			Message: "The supervisor reported execution started.",
		})
	})
	return err
}

func (s *runService) InternalRecordExecutionCompleted(
	ctx context.Context,
	runID string,
	submission models.RunSubmission,
) error {
	_, err := s.updateRunStatus(ctx, runID, func(status *models.RunStatus) {
		status.Submission = &submission

		meta.SetStatusCondition(&status.Conditions, metav1.Condition{
			Type:    models.RunExecutionCompletedCondition,
			Status:  metav1.ConditionTrue,
			Reason:  models.RunReasonExecutionCompleted,
			Message: "Execution finished with an accepted submission.",
		})
	})
	return err
}

func (s *runService) InternalRecordFailure(
	ctx context.Context,
	runID string,
	failure models.RunFailure,
) (bool, error) {
	return s.updateRunStatus(ctx, runID, func(status *models.RunStatus) {
		status.Failure = &failure

		meta.SetStatusCondition(&status.Conditions, metav1.Condition{
			Type:    models.RunFailedCondition,
			Status:  metav1.ConditionTrue,
			Reason:  models.RunReasonTerminalFailure,
			Message: failure.Message,
		})
	})
}

func (s *runService) updateRunStatus(
	ctx context.Context,
	runID string,
	update func(*models.RunStatus),
) (bool, error) {
	changed := false

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		run, err := s.runsStore.GetForUpdate(txCtx, runID)
		if err != nil {
			return err
		}

		status := run.Status
		status.Conditions = slices.Clone(run.Status.Conditions)

		update(&status)
		status.Phase = phaseForRunStatus(status)

		if equality.Semantic.DeepEqual(run.Status, status) {
			return nil
		}

		if err := s.runsStore.UpdateStatus(txCtx, runID, status); err != nil {
			return err
		}

		changed = true
		return nil
	})
	return changed, err
}

func phaseForRunStatus(status models.RunStatus) models.RunPhase {
	switch {
	case meta.IsStatusConditionTrue(status.Conditions, models.RunFailedCondition):
		return models.RunFailed
	case meta.IsStatusConditionTrue(status.Conditions, models.RunCompletedCondition):
		return models.RunCompleted
	case meta.IsStatusConditionTrue(status.Conditions, models.RunExecutionCompletedCondition):
		return models.RunPublishing
	case meta.IsStatusConditionTrue(status.Conditions, models.RunExecutionStartedCondition):
		return models.RunRunning
	case meta.FindStatusCondition(status.Conditions, models.RunComputeReadyCondition) != nil:
		return models.RunPreparing
	}
	return status.Phase
}

func (s *runService) InternalRecordArtifactsPublished(
	ctx context.Context,
	runID string,
	artifacts []models.RunArtifact,
) error {
	_, err := s.updateRunStatus(ctx, runID, func(status *models.RunStatus) {
		status.Artifacts = slices.Clone(artifacts)
		meta.SetStatusCondition(&status.Conditions, metav1.Condition{
			Type:    models.RunArtifactsPublishedCondition,
			Status:  metav1.ConditionTrue,
			Reason:  models.RunReasonArtifactsPublished,
			Message: "Accepted artifacts have been retained.",
		})
	})
	return err
}

func (s *runService) InternalRecordCheckpointPublished(
	ctx context.Context,
	runID string,
	checkpoint models.RunCheckpoint,
) error {
	_, err := s.updateRunStatus(ctx, runID, func(status *models.RunStatus) {
		status.Checkpoint = &checkpoint
		meta.SetStatusCondition(&status.Conditions, metav1.Condition{
			Type:    models.RunCheckpointPublishedCondition,
			Status:  metav1.ConditionTrue,
			Reason:  models.RunReasonCheckpointPublished,
			Message: "The checkpoint has been retained.",
		})
	})
	return err
}

func (s *runService) InternalRecordCompleted(ctx context.Context, runID string) error {
	_, err := s.updateRunStatus(ctx, runID, func(status *models.RunStatus) {
		if meta.IsStatusConditionTrue(status.Conditions, models.RunCompletedCondition) {
			return
		}
		now := time.Now().UTC()
		status.CompletedAt = &now
		meta.SetStatusCondition(&status.Conditions, metav1.Condition{
			Type:               models.RunCompletedCondition,
			Status:             metav1.ConditionTrue,
			LastTransitionTime: metav1.NewTime(now),
			Reason:             models.RunReasonProcessingCompleted,
			Message:            "Run processing has completed.",
		})
	})
	return err
}
