package services

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"strconv"
	"strings"

	supervisor "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/supervisor/sdk"
	"github.com/google/uuid"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type RunStreamService interface {
	OpenEvents(
		ctx context.Context,
		projectID string,
		sessionID string,
		runID string,
		cursor string,
	) (*RunStream[supervisor.RunEvent], error)
	OpenAudit(
		ctx context.Context,
		projectID string,
		sessionID string,
		runID string,
		cursor string,
	) (*RunStream[supervisor.AuditRecord], error)
}

type RunStreamServiceSpec struct {
	RunsService    RunService
	InstancesStore stores.ComputeInstanceStore
	Supervisor     SupervisorService
}

type runStreamService struct {
	runsService    RunService
	instancesStore stores.ComputeInstanceStore
	supervisor     SupervisorService
}

type streamReader[T any] interface {
	Events() iter.Seq2[T, error]
	Close() error
}

type RunStream[T any] struct {
	ComputeInstanceID string
	reader            streamReader[T]
}

type streamCursor struct {
	ComputeInstanceID string
	Sequence          int64
}

func NewRunStreamService(spec RunStreamServiceSpec) RunStreamService {
	return &runStreamService{
		runsService:    spec.RunsService,
		instancesStore: spec.InstancesStore,
		supervisor:     spec.Supervisor,
	}
}

func (s *runStreamService) OpenEvents(
	ctx context.Context,
	projectID string,
	sessionID string,
	runID string,
	cursor string,
) (*RunStream[supervisor.RunEvent], error) {
	run, err := s.runsService.Get(ctx, projectID, sessionID, runID)
	if err != nil {
		return nil, err
	}
	instance, afterSequence, err := s.resolveStreamSource(ctx, run, cursor)
	if err != nil {
		return nil, err
	}

	reader, err := s.supervisor.OpenEvents(ctx, instance, runID, afterSequence)
	if err != nil {
		return nil, classifyStreamOpenError(ctx, run, err)
	}

	return &RunStream[supervisor.RunEvent]{
		ComputeInstanceID: instance.ID,
		reader:            reader,
	}, nil
}

func (s *runStreamService) OpenAudit(
	ctx context.Context,
	projectID string,
	sessionID string,
	runID string,
	cursor string,
) (*RunStream[supervisor.AuditRecord], error) {
	run, err := s.runsService.GetForAudit(ctx, projectID, sessionID, runID)
	if err != nil {
		return nil, err
	}
	instance, afterSequence, err := s.resolveStreamSource(ctx, run, cursor)
	if err != nil {
		return nil, err
	}

	reader, err := s.supervisor.OpenAudit(ctx, instance, runID, afterSequence)
	if err != nil {
		return nil, classifyStreamOpenError(ctx, run, err)
	}

	return &RunStream[supervisor.AuditRecord]{
		ComputeInstanceID: instance.ID,
		reader:            reader,
	}, nil
}

func (s *RunStream[T]) Events() iter.Seq2[T, error] {
	return s.reader.Events()
}

func (s *RunStream[T]) Close() error {
	return s.reader.Close()
}

func (s *RunStream[T]) Cursor(sequence int64) string {
	return s.ComputeInstanceID + ":" + strconv.FormatInt(sequence, 10)
}

func (s *runStreamService) resolveStreamSource(
	ctx context.Context,
	run *models.Run,
	cursor string,
) (*models.ComputeInstance, int64, error) {
	position, err := parseStreamCursor(cursor)
	if err != nil {
		return nil, 0, err
	}

	instanceID := run.Status.ComputeInstanceID
	if instanceID == nil {
		return nil, 0, apperrors.StreamNotReady()
	}

	if position.ComputeInstanceID != "" && position.ComputeInstanceID != *instanceID {
		return nil, 0, apperrors.StreamSourceLost()
	}

	instance, err := s.instancesStore.Get(ctx, *instanceID)
	if apperrors.IsNotFound(err) {
		return nil, 0, apperrors.StreamSourceLost()
	}
	if err != nil {
		return nil, 0, err
	}

	if computeInstanceConfirmedGone(instance) {
		return nil, 0, apperrors.StreamSourceLost()
	}

	return instance, position.Sequence, nil
}

func computeInstanceConfirmedGone(instance *models.ComputeInstance) bool {
	condition := meta.FindStatusCondition(instance.Status.Conditions, models.ComputeInstanceReadyCondition)
	return condition != nil &&
		condition.Status == metav1.ConditionFalse &&
		condition.Reason == models.ComputeInstanceReasonGone
}

func parseStreamCursor(value string) (streamCursor, error) {
	if value == "" {
		return streamCursor{}, nil
	}

	instanceID, sequenceText, found := strings.Cut(value, ":")
	if !found {
		return streamCursor{}, apperrors.InvalidRequest(
			"Stream cursor must contain a compute instance ID and sequence.",
		)
	}

	if _, err := uuid.Parse(instanceID); err != nil {
		return streamCursor{}, apperrors.InvalidRequest(
			"Stream cursor contains an invalid compute instance ID.",
		)
	}

	sequence, err := strconv.ParseInt(sequenceText, 10, 64)
	if err != nil || sequence < 1 {
		return streamCursor{}, apperrors.InvalidRequest(
			"Stream cursor sequence must be a positive integer.",
		)
	}

	return streamCursor{
		ComputeInstanceID: instanceID,
		Sequence:          sequence,
	}, nil
}

func classifyStreamOpenError(ctx context.Context, run *models.Run, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	var supervisorError *sdk.Error
	if errors.As(err, &supervisorError) && supervisorError.StatusCode == http.StatusNotFound {
		return apperrors.StreamNotReady()
	}

	// Before execution starts, any failure to open is treated as the sandbox still starting.
	if !run.Status.HasExecutionStarted() {
		notReady := apperrors.StreamNotReady()
		notReady.Cause = err
		return notReady
	}

	return apperrors.StreamUnavailable(err)
}
