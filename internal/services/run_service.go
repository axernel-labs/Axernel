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
	"strings"
	"time"

	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/db"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/internal/validator"
	"github.com/axernel-labs/axernel/internal/worker/checkpointreaper"
	runworker "github.com/axernel-labs/axernel/internal/worker/run"
	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/axernel-labs/axernel/pkg/worker"
	"github.com/samber/lo"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type RunInput = validator.RunInput

type CreateRunInput struct {
	MCPCredentials      []MCPCredentialsInput `json:"mcpCredentials,omitempty"`
	IdempotencyKey      string                `json:"-"`
	Input               RunInput              `json:"input"`
	TimeoutMinutes      *int32                `json:"timeoutMinutes,omitempty"`
	ReplacePendingInput bool                  `json:"replacePendingInput,omitempty"`
}

type RunEnqueuer interface {
	Enqueue(operand worker.Operand) error
}

type RunDetails struct {
	Run        *models.Run
	Usage      *models.RunUsage
	Checkpoint *models.RunCheckpoint
}

type RunService interface {
	InternalRecordCancelled(ctx context.Context, runID string) (*models.Run, error)
	RequestCancellation(
		ctx context.Context,
		projectID string,
		sessionID string,
		runID string,
	) (accepted bool, details *RunDetails, err error)

	List(
		ctx context.Context,
		projectID string,
		sessionID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.Run], error)

	InternalRecordCompleted(ctx context.Context, run *models.Run) (bool, error)
	InternalRecordArtifactsPublished(ctx context.Context, runID string, artifacts []models.RunArtifact) error
	InternalRecordComputeCondition(
		ctx context.Context,
		runID string,
		condition metav1.Condition,
	) (changed bool, err error)
	InternalRecordExecutionStarted(ctx context.Context, runID string, executionStartedAt time.Time) error
	InternalRecordExecutionCompleted(
		ctx context.Context,
		runID string,
		submission models.RunSubmission,
		executionCompletedAt time.Time,
	) error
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
	) (details *RunDetails, created bool, err error)
	Get(
		ctx context.Context,
		projectID string,
		sessionID string,
		runID string,
	) (*models.Run, error)
	GetDetails(
		ctx context.Context,
		projectID string,
		sessionID string,
		runID string,
	) (*RunDetails, error)
	ListDetails(
		ctx context.Context,
		projectID string,
		sessionID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[RunDetails], error)
	GetForAudit(ctx context.Context, projectID, sessionID, runID string) (*models.Run, error)
}

type selectedRunMCPCredentials struct {
	Record         models.RunMCPCredentials
	ConnectionName string
	Headers        map[string]string
}

type RunServiceSpec struct {
	FileService                FileService
	MCPAuthorizationsStore     stores.MCPAuthorizationStore
	MCPCredentialsValidator    validator.MCPCredentialsValidator
	MCPConnectionsStore        stores.MCPConnectionStore
	SessionMCPCredentialsStore stores.SessionMCPCredentialsStore
	RunMCPCredentialsStore     stores.RunMCPCredentialsStore
	OrganisationResolver       auth.OrganisationResolver
	SecretService              SecretService
	Logger                     logger.Logger
	Enqueuer                   RunEnqueuer
	PermissionService          auth.PermissionService
	RunStore                   stores.RunStore
	RunCheckpointStore         stores.RunCheckpointStore
	RunUsageStore              stores.RunUsageStore
	SessionStore               stores.SessionStore
	AgentVersionStore          stores.AgentVersionStore
	ConfiguredModelStore       stores.ConfiguredModelStore
	Validator                  validator.RunValidator
	AtomicExecutor             stores.AtomicExecutor
}

type runService struct {
	files                      FileService
	mcpAuthorizationsStore     stores.MCPAuthorizationStore
	mcpCredentialsValidator    validator.MCPCredentialsValidator
	mcpConnectionsStore        stores.MCPConnectionStore
	sessionMCPCredentialsStore stores.SessionMCPCredentialsStore
	runMCPCredentialsStore     stores.RunMCPCredentialsStore
	organisationResolver       auth.OrganisationResolver
	secrets                    SecretService
	logger                     logger.Logger
	enqueuer                   RunEnqueuer
	permissions                auth.PermissionService
	runsStore                  stores.RunStore
	checkpointStore            stores.RunCheckpointStore
	runUsageStore              stores.RunUsageStore
	sessionsStore              stores.SessionStore
	agentVersionsStore         stores.AgentVersionStore
	configuredModelsStore      stores.ConfiguredModelStore
	validator                  validator.RunValidator
	atomicExecutor             stores.AtomicExecutor
}

func NewRunService(spec RunServiceSpec) RunService {
	return &runService{
		files:                      spec.FileService,
		mcpAuthorizationsStore:     spec.MCPAuthorizationsStore,
		mcpCredentialsValidator:    spec.MCPCredentialsValidator,
		mcpConnectionsStore:        spec.MCPConnectionsStore,
		sessionMCPCredentialsStore: spec.SessionMCPCredentialsStore,
		runMCPCredentialsStore:     spec.RunMCPCredentialsStore,
		organisationResolver:       spec.OrganisationResolver,
		secrets:                    spec.SecretService,
		logger:                     spec.Logger,
		enqueuer:                   spec.Enqueuer,
		permissions:                spec.PermissionService,
		runsStore:                  spec.RunStore,
		checkpointStore:            spec.RunCheckpointStore,
		runUsageStore:              spec.RunUsageStore,
		sessionsStore:              spec.SessionStore,
		agentVersionsStore:         spec.AgentVersionStore,
		configuredModelsStore:      spec.ConfiguredModelStore,
		validator:                  spec.Validator,
		atomicExecutor:             spec.AtomicExecutor,
	}
}

func (s *runService) Create(
	ctx context.Context,
	projectID string,
	sessionID string,
	input CreateRunInput,
) (details *RunDetails, created bool, err error) {
	var run *models.Run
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
			"",
			auth.RunCreate,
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

	details, err = s.runDetailsForWriteResponse(ctx, run)
	return details, created, err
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
	if session.ClosedAt != nil {
		return nil, apperrors.SessionClosed(session.ID)
	}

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

	model, err := s.configuredModelsStore.Get(ctx, version.ConfiguredModelID)
	if err != nil {
		return nil, err
	}
	if err := checkModelUsable(model); err != nil {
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

	if err := s.checkPendingInputRequest(ctx, session.ID, input); err != nil {
		return nil, err
	}

	attachments, err := s.files.ResolveAttachmentsForProject(ctx, session.ProjectID, input.Input.Attachments)
	if err != nil {
		return nil, err
	}

	credentials, err := s.prepareRunMCPCredentials(ctx, session, version.Spec.MCPConnections, input.MCPCredentials)
	if err != nil {
		return nil, err
	}
	if err := s.lockRunMCPAuthorizations(ctx, session.ProjectID, credentials); err != nil {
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
			Input: models.RunInput{
				Data:        input.Input.Data,
				Reply:       input.Input.Reply,
				Attachments: attachments,
			},
			TimeoutMinutes: timeoutMinutes,
		},
		Status: models.RunStatus{
			Phase: models.RunPending,
		},
	})
	if err != nil {
		return nil, err
	}

	if err := s.createRunMCPCredentials(
		ctx,
		session.ProjectID,
		run.ID,
		credentials,
	); err != nil {
		return nil, err
	}

	return run, nil
}

func (s *runService) checkPendingInputRequest(ctx context.Context, sessionID string, input CreateRunInput) error {
	latestRuns, err := s.runsStore.ListLatestForSessions(ctx, []string{sessionID})
	if err != nil {
		return err
	}
	pendingRun, hasPendingInput := lo.Find(latestRuns, func(run models.Run) bool { return run.Status.AwaitsReply() })
	reply := input.Input.Reply

	switch {
	case reply != nil && input.ReplacePendingInput:
		return apperrors.InvalidRequest("replacePendingInput applies only to task runs, not replies.")
	case reply != nil && (!hasPendingInput || reply.ToRunID != pendingRun.ID):
		return apperrors.InputRequestSuperseded(reply.ToRunID)
	case reply == nil && hasPendingInput && !input.ReplacePendingInput:
		return apperrors.InputRequired(pendingRun.ID)
	default:
		return nil
	}
}

func (s *runService) List(
	ctx context.Context,
	projectID string,
	sessionID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.Run], error) {
	session, err := s.sessionsStore.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session.ProjectID != projectID {
		return nil, apperrors.NotFound("Session not found.")
	}
	access, err := s.permissions.ListAccess(ctx, auth.ProjectScope(projectID), auth.ResourceRuns)
	if err != nil {
		return nil, err
	}
	return s.runsStore.List(ctx, session.ID, access, params)
}

func (s *runService) ListDetails(
	ctx context.Context,
	projectID string,
	sessionID string,
	params stores.ListParams,
) (*stores.PaginatedResult[RunDetails], error) {
	runs, err := s.List(ctx, projectID, sessionID, params)
	if err != nil {
		return nil, err
	}

	items, err := s.loadRunDetails(ctx, runs.Items)
	if err != nil {
		return nil, err
	}

	return &stores.PaginatedResult[RunDetails]{
		Items:      items,
		Total:      runs.Total,
		Page:       runs.Page,
		PageSize:   runs.PageSize,
		TotalPages: runs.TotalPages,
	}, nil
}

func (s *runService) Get(
	ctx context.Context,
	projectID string,
	sessionID string,
	runID string,
) (*models.Run, error) {
	return s.getAuthorized(ctx, projectID, sessionID, runID, auth.RunRead)
}

func (s *runService) GetDetails(
	ctx context.Context,
	projectID string,
	sessionID string,
	runID string,
) (*RunDetails, error) {
	run, err := s.Get(ctx, projectID, sessionID, runID)
	if err != nil {
		return nil, err
	}

	items, err := s.loadRunDetails(ctx, []models.Run{*run})
	if err != nil {
		return nil, err
	}
	return &items[0], nil
}

func (s *runService) GetForAudit(ctx context.Context, projectID, sessionID, runID string) (*models.Run, error) {
	return s.getAuthorized(ctx, projectID, sessionID, runID, auth.RunReadAudit)
}

func (s *runService) getAuthorized(
	ctx context.Context,
	projectID, sessionID, runID string,
	permission auth.Permission,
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
		run.ID,
		permission,
	); err != nil {
		return nil, err
	}

	return run, nil
}

func (s *runService) loadRunDetails(ctx context.Context, runs []models.Run) ([]RunDetails, error) {
	if len(runs) == 0 {
		return []RunDetails{}, nil
	}

	runIDs := lo.Map(runs, func(run models.Run, _ int) string { return run.ID })

	usages, err := s.runUsageStore.List(ctx, runIDs)
	if err != nil {
		return nil, err
	}

	checkpoints, err := s.checkpointStore.ListByRunIDs(ctx, runIDs)
	if err != nil {
		return nil, err
	}

	usageByRun := lo.KeyBy(lo.ToSlicePtr(usages), func(usage *models.RunUsage) string { return usage.RunID })
	checkpointByRun := lo.KeyBy(lo.ToSlicePtr(checkpoints), func(cp *models.RunCheckpoint) string { return cp.RunID })

	details := make([]RunDetails, len(runs))
	for i := range runs {
		run := &runs[i]
		details[i] = RunDetails{Run: run, Usage: usageByRun[run.ID]}
		if run.Status.IsCheckpointPublished() {
			details[i].Checkpoint = checkpointByRun[run.ID]
		}
	}
	return details, nil
}

func (s *runService) runDetailsForWriteResponse(ctx context.Context, run *models.Run) (*RunDetails, error) {
	details := &RunDetails{Run: run}
	if run.Status.IsCheckpointPublished() {
		checkpoint, err := s.checkpointStore.Get(ctx, run.ID)
		if err != nil {
			return nil, err
		}
		details.Checkpoint = checkpoint
	}
	return details, nil
}

func (s *runService) RequestCancellation(
	ctx context.Context,
	projectID string,
	sessionID string,
	runID string,
) (accepted bool, details *RunDetails, err error) {
	var run *models.Run
	err = s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		run, err = s.runsStore.GetForUpdate(txCtx, runID)
		if err != nil {
			return err
		}

		if err := s.checkRunCancellationAccess(txCtx, projectID, sessionID, run); err != nil {
			return err
		}

		if run.CancellationRequestedAt != nil {
			accepted = true
			if !meta.IsStatusConditionTrue(run.Status.Conditions, models.RunCompletedCondition) {
				s.enqueueRunAfterCommit(txCtx, run.ID)
			}
			return nil
		}

		if run.Status.IsCompleted() || run.Status.IsFailed() || run.Status.IsCancelled() {
			return nil
		}

		requestedAt := time.Now().UTC()
		run.CancellationRequestedAt = &requestedAt

		if err := s.runsStore.UpdateCancellationRequestedAt(txCtx, run.ID, requestedAt); err != nil {
			return err
		}

		accepted = true
		s.enqueueRunAfterCommit(txCtx, run.ID)
		return nil
	})
	if err != nil {
		return false, nil, err
	}

	details, err = s.runDetailsForWriteResponse(ctx, run)
	return accepted, details, err
}

func (s *runService) checkRunCancellationAccess(
	ctx context.Context,
	projectID string,
	sessionID string,
	run *models.Run,
) error {
	if run.SessionID != sessionID {
		return apperrors.NotFound("Run not found.")
	}

	session, err := s.sessionsStore.Get(ctx, run.SessionID)
	if err != nil {
		return err
	}
	if session.ProjectID != projectID {
		return apperrors.NotFound("Run not found.")
	}

	return s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		run.ID,
		auth.RunCancel,
	)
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
			Message: "Idempotency key was already used with a different run request.",
		}
	default:
		return run, nil
	}
}

func hashRunRequest(input CreateRunInput) (string, error) {
	input.MCPCredentials = slices.Clone(input.MCPCredentials)
	slices.SortFunc(input.MCPCredentials, func(left, right MCPCredentialsInput) int {
		return strings.Compare(left.ConnectionName, right.ConnectionName)
	})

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
	_, err := s.updateRunStatus(ctx, runID, func(status *models.RunStatus) {
		// Already recorded, so don't count it twice.
		if status.ComputeInstanceID != nil && *status.ComputeInstanceID == computeInstanceID {
			return
		}
		status.ComputeInstanceID = &computeInstanceID
		status.ComputeInstancesUsed++
	})
	return err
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
	executionStartedAt time.Time,
) error {
	_, err := s.updateRunStatus(ctx, runID, func(status *models.RunStatus) {
		if status.ExecutionStartedAt == nil {
			utcExecutionStartedAt := executionStartedAt.UTC()
			status.ExecutionStartedAt = &utcExecutionStartedAt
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
	executionCompletedAt time.Time,
) error {
	_, err := s.updateRunStatus(ctx, runID, func(status *models.RunStatus) {
		status.Submission = &submission
		if status.ExecutionCompletedAt == nil && !executionCompletedAt.IsZero() {
			utcExecutionCompletedAt := executionCompletedAt.UTC()
			status.ExecutionCompletedAt = &utcExecutionCompletedAt
		}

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
	return s.recordRunOutcome(ctx, runID, metav1.Condition{
		Type:    models.RunFailedCondition,
		Status:  metav1.ConditionTrue,
		Reason:  models.RunReasonTerminalFailure,
		Message: failure.Message,
	}, &failure)
}

func (s *runService) InternalRecordCancelled(ctx context.Context, runID string) (*models.Run, error) {
	_, err := s.recordRunOutcome(ctx, runID, metav1.Condition{
		Type:    models.RunCancelledCondition,
		Status:  metav1.ConditionTrue,
		Reason:  models.RunReasonCancellationRecorded,
		Message: "Run cancellation has been recorded; stopping and cleanup are pending.",
	}, nil)
	if err != nil {
		return nil, err
	}
	return s.runsStore.Get(ctx, runID)
}

func (s *runService) recordRunOutcome(
	ctx context.Context,
	runID string,
	condition metav1.Condition,
	failure *models.RunFailure,
) (bool, error) {
	return s.updateRunStatus(ctx, runID, func(status *models.RunStatus) {
		if status.IsCompleted() || status.IsFailed() || status.IsCancelled() {
			return
		}
		meta.SetStatusCondition(&status.Conditions, condition)
		status.Failure = failure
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
		if run.Status.IsCompleted() {
			return nil
		}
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
	case meta.IsStatusConditionTrue(status.Conditions, models.RunCancelledCondition):
		return models.RunCancelled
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

func (s *runService) InternalRecordCompleted(ctx context.Context, run *models.Run) (bool, error) {
	completed := false
	checkpointPublished := false
	changed, err := s.updateRunStatus(ctx, run.ID, func(status *models.RunStatus) {
		if status.IsCompleted() {
			completed = true
			return
		}
		if status.IsFailed() != run.Status.IsFailed() || status.IsCancelled() != run.Status.IsCancelled() {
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
		completed = true
		checkpointPublished = status.IsCheckpointPublished()
	})
	if err != nil {
		return false, err
	}
	if changed && checkpointPublished {
		s.enqueueCheckpointReaperAfterCommit(ctx, run.SessionID)
	}
	return completed, nil
}

func (s *runService) enqueueCheckpointReaperAfterCommit(ctx context.Context, sessionID string) {
	db.OnPostCommit(ctx, func() {
		operand := checkpointreaper.CheckpointReaperOperand{SessionID: sessionID}
		if err := s.enqueuer.Enqueue(operand); err != nil {
			s.logger.WithField("session_id", sessionID).Error(ctx, "enqueue checkpoint reaper: %v", err)
		}
	})
}

func (s *runService) prepareRunMCPCredentials(
	ctx context.Context,
	session *models.Session,
	agentMCPConnections []models.AgentMCPConnection,
	suppliedCredentials []MCPCredentialsInput,
) ([]selectedRunMCPCredentials, error) {
	if err := s.mcpCredentialsValidator.Validate(
		ctx,
		session.ProjectID,
		agentMCPConnections,
		suppliedCredentials,
	); err != nil {
		return nil, err
	}
	if len(agentMCPConnections) == 0 {
		return nil, nil
	}

	sessionCredentials, err := s.sessionMCPCredentialsStore.ListForSession(ctx, session.ID)
	if err != nil {
		return nil, err
	}

	return s.selectEffectiveMCPCredentials(
		ctx,
		session.ProjectID,
		agentMCPConnections,
		sessionCredentials,
		suppliedCredentials,
	)
}

func (s *runService) selectEffectiveMCPCredentials(
	ctx context.Context,
	projectID string,
	agentMCPConnections []models.AgentMCPConnection,
	sessionCredentials []models.SessionMCPCredentials,
	runCredentials []MCPCredentialsInput,
) ([]selectedRunMCPCredentials, error) {
	sessionCredentialsByConnectionID := make(map[string]models.SessionMCPCredentials, len(sessionCredentials))
	for _, credentials := range sessionCredentials {
		sessionCredentialsByConnectionID[credentials.ConnectionID] = credentials
	}

	runCredentialsByConnectionName := make(map[string]MCPCredentialsInput, len(runCredentials))
	for _, credentials := range runCredentials {
		runCredentialsByConnectionName[credentials.ConnectionName] = credentials
	}

	selectedCredentials := make([]selectedRunMCPCredentials, 0, len(agentMCPConnections))
	for _, agentConnection := range agentMCPConnections {
		connection, err := s.mcpConnectionsStore.Get(ctx, agentConnection.ConnectionID)
		if err != nil {
			return nil, err
		}
		if connection.Authentication.Type == models.MCPAuthenticationNone {
			continue
		}

		runOverride, hasRunOverride := runCredentialsByConnectionName[agentConnection.ConnectionName]
		sessionDefault, hasSessionDefault := sessionCredentialsByConnectionID[agentConnection.ConnectionID]

		selected := selectedRunMCPCredentials{
			Record:         models.RunMCPCredentials{ConnectionID: connection.ID},
			ConnectionName: connection.Name,
		}
		switch {
		case hasRunOverride:
			selected.Record.Source = models.MCPCredentialSourceRunOverride
			selected.Record.AuthorizationID = runOverride.AuthorizationID
			selected.Headers = runOverride.Headers
		case hasSessionDefault:
			selected.Record.Source = models.MCPCredentialSourceSessionDefault
			selected.Record.AuthorizationID = sessionDefault.AuthorizationID
			selected.Record.HeadersSecretID = sessionDefault.HeadersSecretID
		default:
			return nil, apperrors.InvalidRequest(
				fmt.Sprintf("MCP credentials are required for connection %q.", agentConnection.ConnectionName),
			)
		}

		// Run or session mcp credential can use inline headers hence this check.
		usesReusableAuthorization := selected.Record.AuthorizationID != nil
		if usesReusableAuthorization {
			if err := s.permissions.Check(
				ctx,
				auth.ProjectScope(projectID),
				*selected.Record.AuthorizationID,
				auth.MCPAuthorizationExecute,
			); err != nil {
				return nil, err
			}
		}
		selectedCredentials = append(selectedCredentials, selected)
	}

	return selectedCredentials, nil
}

func (s *runService) lockRunMCPAuthorizations(
	ctx context.Context,
	projectID string,
	credentials []selectedRunMCPCredentials,
) error {
	authorizationIDs := make([]string, 0, len(credentials))
	for _, credential := range credentials {
		if credential.Record.AuthorizationID != nil {
			authorizationIDs = append(authorizationIDs, *credential.Record.AuthorizationID)
		}
	}

	slices.Sort(authorizationIDs)
	authorizationIDs = slices.Compact(authorizationIDs)

	for _, authorizationID := range authorizationIDs {
		mcpAuth, err := s.mcpAuthorizationsStore.GetForUpdate(ctx, authorizationID)
		if err != nil {
			return err
		}
		if mcpAuth.ProjectID != projectID {
			return apperrors.NotFound("MCP authorization was not found.")
		}
		if mcpAuth.DeletionTimestamp != nil {
			return apperrors.MCPAuthorizationDeleting(mcpAuth.ID)
		}
	}

	return nil
}

func (s *runService) createRunMCPCredentials(
	ctx context.Context,
	projectID string,
	runID string,
	selectedCredentials []selectedRunMCPCredentials,
) error {
	if len(selectedCredentials) == 0 {
		return nil
	}

	organisationID, err := s.organisationResolver.OrganisationID(ctx, projectID)
	if err != nil {
		return err
	}

	for _, credentials := range selectedCredentials {
		runCredentials := credentials.Record
		runCredentials.RunID = runID

		if credentials.Headers != nil {
			secret, err := s.secrets.CreateInternal(
				ctx,
				&organisationID,
				fmt.Sprintf("run-%s-mcp-%s", runID, credentials.ConnectionName),
				models.SecretData(credentials.Headers),
			)
			if err != nil {
				return err
			}

			runCredentials.HeadersSecretID = &secret.ID
		}
		if _, err := s.runMCPCredentialsStore.Create(ctx, &runCredentials); err != nil {
			return err
		}
	}

	return nil
}
