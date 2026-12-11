package services

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"sync"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/artifacts"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
	runworker "github.com/Stackdome/Axernel-Strands/supervisor/internal/worker"
)

var ErrInvalidAssignment = errors.New("invalid run assignment")
var ErrCheckpointNotReady = errors.New("checkpoint is not ready")

type RunService interface {
	RequestCancellation(ctx context.Context, runID string) (accepted bool, run models.Run, err error)
	Assign(ctx context.Context, runID string, assignment models.RunAssignment) (models.Run, bool, error)
	Get(ctx context.Context, runID string) (models.Run, error)
	GetDetails(ctx context.Context, runID string) (models.RunDetails, error)
	GetCheckpoint(ctx context.Context, runID string) (models.RunCheckpoint, error)
	Credentials(runID string) (map[string]string, bool)
	RecordSessionID(ctx context.Context, runID, sessionID string) error
	RecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error
	RecordCredentialsUnavailable(ctx context.Context, runID string) error
	RecordCredentialsAvailable(ctx context.Context, runID string) error
	AllocateRunAttempt(ctx context.Context, runID string) (models.Run, error)
	RecordFailure(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error
	// RecordCheckpointNotReady reports pending, in-progress, or failed capture without completing the run.
	RecordCheckpointNotReady(ctx context.Context, runID string, runAttempt int, reason, message string) error
	// RecordCheckpointReady saves captured metadata and readiness together without completing the run.
	RecordCheckpointReady(ctx context.Context, runID string, runAttempt int, checkpoint models.RunCheckpoint) error
	// RecordExecutionCompleted records a stopped runner with a verified accepted submission.
	RecordExecutionCompleted(ctx context.Context, runID string, runAttempt int) error
	// RecordProcessingCompleted adds Completed while preserving the existing outcome.
	RecordProcessingCompleted(ctx context.Context, runID string, runAttempt int) error
	// RecordCompletedWithFailure adds Failed and Completed with the failure details.
	RecordCompletedWithFailure(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error
	RecordCompletedWithCancellation(ctx context.Context, runID string, runAttempt int) error
	// RecordCompletedWithInterruption adds Interrupted and Completed with the interruption reason.
	RecordCompletedWithInterruption(ctx context.Context, runID string, runAttempt int, reason string) error
}

type RunEnqueuer interface {
	Enqueue(operand worker.Operand) error
}

type runService struct {
	store       stores.RunStore
	submissions stores.RunSubmissionStore
	queue       RunEnqueuer
	mu          sync.RWMutex
	credentials map[string]map[string]string
}

type RunServiceSpec struct {
	Runs        stores.RunStore
	Submissions stores.RunSubmissionStore
	Queue       RunEnqueuer
}

func NewRunService(spec RunServiceSpec) RunService {
	return &runService{
		store:       spec.Runs,
		submissions: spec.Submissions,
		queue:       spec.Queue,
		credentials: make(map[string]map[string]string),
	}
}

func (s *runService) Assign(ctx context.Context, runID string, assignment models.RunAssignment) (models.Run, bool, error) {
	if !artifacts.IsRunDirectoryName(runID) || !credentialsPresent(assignment) {
		return models.Run{}, false, ErrInvalidAssignment
	}
	if assignment.Spec.Input.Reply != nil && assignment.Spec.SessionID == nil {
		return models.Run{}, false, ErrInvalidAssignment
	}
	run := models.Run{
		ID:     runID,
		Spec:   assignment.Spec,
		Status: models.RunStatus{},
	}
	run, created, err := s.store.Create(ctx, run)
	if err != nil {
		return models.Run{}, false, err
	}
	s.mu.Lock()
	s.credentials[run.ID] = maps.Clone(assignment.Credentials)
	s.mu.Unlock()

	if err := s.store.RecordCredentialsAvailable(ctx, run.ID); err != nil {
		return models.Run{}, false, err
	}
	run, err = s.store.Get(ctx, run.ID)
	if err != nil {
		return models.Run{}, false, err
	}
	if err := s.queue.Enqueue(runworker.RunOperand{ID: run.ID}); err != nil {
		return models.Run{}, false, err
	}
	return run, created, nil
}

func (s *runService) RequestCancellation(
	ctx context.Context,
	runID string,
) (accepted bool, run models.Run, err error) {
	if err := s.store.RecordCancellationRequested(ctx, runID, time.Now().UTC()); err != nil {
		return false, models.Run{}, err
	}

	run, err = s.store.Get(ctx, runID)
	if err != nil {
		return false, models.Run{}, err
	}

	if run.Status.CancellationRequestedAt == nil {
		// Execution completion, failure, or another terminal outcome won.
		return false, run, nil
	}

	if run.Status.IsConditionTrue(models.RunCompletedCondition) {
		// The request was accepted, and run processing has finished with its final outcome.
		return true, run, nil
	}

	// Also re-enqueue repeated requests to recover from an earlier enqueue failure.
	if err := s.queue.Enqueue(runworker.RunOperand{ID: run.ID}); err != nil {
		return true, run, err
	}

	// The request is persisted; the worker will stop execution or preserve its outcome.
	return true, run, nil
}

func (s *runService) Get(ctx context.Context, runID string) (models.Run, error) {
	return s.store.Get(ctx, runID)
}

func (s *runService) GetDetails(ctx context.Context, runID string) (models.RunDetails, error) {
	run, err := s.store.Get(ctx, runID)
	if err != nil {
		return models.RunDetails{}, err
	}
	saved, err := s.submissions.Get(ctx, runID, run.Status.RunAttempt)
	if err != nil {
		return models.RunDetails{}, err
	}
	details := models.RunDetails{Run: run}
	if saved != nil {
		details.Submission = &saved.Submission
	}
	return details, nil
}

func (s *runService) GetCheckpoint(ctx context.Context, runID string) (models.RunCheckpoint, error) {
	run, err := s.store.Get(ctx, runID)
	if err != nil {
		return models.RunCheckpoint{}, err
	}
	if !run.Status.IsConditionTrue(models.RunCheckpointReadyCondition) {
		return models.RunCheckpoint{}, ErrCheckpointNotReady
	}
	if run.Status.Checkpoint == nil {
		return models.RunCheckpoint{}, fmt.Errorf("run %s has checkpoint readiness without checkpoint metadata", runID)
	}
	return *run.Status.Checkpoint, nil
}

func (s *runService) Credentials(runID string) (map[string]string, bool) {
	s.mu.RLock()
	values, found := s.credentials[runID]
	copy := maps.Clone(values)
	s.mu.RUnlock()
	return copy, found
}

func (s *runService) RecordSessionID(ctx context.Context, runID, sessionID string) error {
	if strings.TrimSpace(sessionID) == "" {
		return models.ErrInvalidSessionID
	}
	run, err := s.store.Get(ctx, runID)
	if err != nil {
		return err
	}
	if run.Spec.SessionID != nil && *run.Spec.SessionID != sessionID {
		return models.ErrSessionMismatch
	}
	return s.store.RecordSessionID(ctx, runID, sessionID)
}

func (s *runService) RecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error {
	return s.store.RecordExecutionStarted(ctx, runID, startedAt)
}

func (s *runService) RecordFailure(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error {
	return s.store.RecordFailure(ctx, runID, runAttempt, failure)
}

func (s *runService) RecordCredentialsUnavailable(ctx context.Context, runID string) error {
	return s.store.RecordCredentialsUnavailable(ctx, runID)
}

func (s *runService) RecordCredentialsAvailable(ctx context.Context, runID string) error {
	return s.store.RecordCredentialsAvailable(ctx, runID)
}

func (s *runService) AllocateRunAttempt(ctx context.Context, runID string) (models.Run, error) {
	if err := s.store.IncrementRunAttempt(ctx, runID); err != nil {
		return models.Run{}, err
	}
	if err := s.store.RecordCredentialsAvailable(ctx, runID); err != nil {
		return models.Run{}, err
	}
	return s.store.Get(ctx, runID)
}

func credentialsPresent(assignment models.RunAssignment) bool {
	values := assignment.Credentials
	if values[assignment.Spec.Model.CredentialRef] == "" {
		return false
	}
	for _, ref := range assignment.Spec.EnvironmentCredentials {
		if values[ref.CredentialRef] == "" {
			return false
		}
	}
	if gateway := assignment.Spec.MCPGateway; gateway != nil && values[gateway.CredentialRef] == "" {
		return false
	}
	return true
}

func (s *runService) RecordCheckpointNotReady(ctx context.Context, runID string, runAttempt int, reason, message string) error {
	return s.store.UpdateStatus(ctx, runID, models.RunStatusUpdate{
		Conditions: []models.RunCondition{{
			Type: models.RunCheckpointReadyCondition, Status: models.RunConditionFalse,
			ObservedRunAttempt: runAttempt, LastTransitionTime: time.Now().UTC(),
			Reason: reason, Message: message,
		}},
	})
}

func (s *runService) RecordCheckpointReady(
	ctx context.Context,
	runID string,
	runAttempt int,
	checkpoint models.RunCheckpoint,
) error {
	return s.store.UpdateStatus(ctx, runID, models.RunStatusUpdate{
		Checkpoint: &checkpoint,
		Conditions: []models.RunCondition{{
			Type: models.RunCheckpointReadyCondition, Status: models.RunConditionTrue,
			ObservedRunAttempt: runAttempt, LastTransitionTime: time.Now().UTC(),
			Reason: models.RunCheckpointCapturedReason, Message: "Workspace and session state captured.",
		}},
	})
}

func (s *runService) RecordExecutionCompleted(ctx context.Context, runID string, runAttempt int) error {
	return s.store.RecordExecutionCompleted(ctx, runID, runAttempt)
}

func (s *runService) RecordProcessingCompleted(ctx context.Context, runID string, runAttempt int) error {
	return s.store.UpdateStatus(ctx, runID, models.RunStatusUpdate{
		Conditions: []models.RunCondition{completedCondition(runAttempt, time.Now().UTC())},
	})
}

func (s *runService) RecordCompletedWithFailure(
	ctx context.Context,
	runID string,
	runAttempt int,
	failure models.RunFailure,
) error {
	now := time.Now().UTC()
	return s.store.UpdateStatus(ctx, runID, models.RunStatusUpdate{
		Failure: &failure,
		Conditions: []models.RunCondition{
			{
				Type: models.RunFailedCondition, Status: models.RunConditionTrue,
				ObservedRunAttempt: runAttempt, LastTransitionTime: now,
				Reason: string(failure.Code), Message: failure.Message,
			},
			completedCondition(runAttempt, now),
		},
	})
}

func (s *runService) RecordCompletedWithCancellation(
	ctx context.Context,
	runID string,
	runAttempt int,
) error {
	now := time.Now().UTC()
	return s.store.UpdateStatus(ctx, runID, models.RunStatusUpdate{
		Conditions: []models.RunCondition{
			{
				Type:               models.RunCancelledCondition,
				Status:             models.RunConditionTrue,
				ObservedRunAttempt: runAttempt,
				LastTransitionTime: now,
				Reason:             "CancellationCompleted",
				Message:            "Cancellation completed; the runner is not running.",
			},
			completedCondition(runAttempt, now),
		},
	})
}

func (s *runService) RecordCompletedWithInterruption(ctx context.Context, runID string, runAttempt int, reason string) error {
	now := time.Now().UTC()
	return s.store.UpdateStatus(ctx, runID, models.RunStatusUpdate{
		Conditions: []models.RunCondition{
			{
				Type: models.RunInterruptedCondition, Status: models.RunConditionTrue,
				ObservedRunAttempt: runAttempt, LastTransitionTime: now,
				Reason: "RunnerInterrupted", Message: reason,
			},
			completedCondition(runAttempt, now),
		},
	})
}

func completedCondition(runAttempt int, now time.Time) models.RunCondition {
	return models.RunCondition{
		Type: models.RunCompletedCondition, Status: models.RunConditionTrue,
		ObservedRunAttempt: runAttempt, LastTransitionTime: now,
		Reason: "FinalizationCompleted", Message: "Supervisor processing has finished for this run attempt.",
	}
}
