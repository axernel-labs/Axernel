package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

type CreateRunInput struct {
	IdempotencyKey string          `json:"-"`
	Input          models.RunInput `json:"input"`
	TimeoutMinutes *int32          `json:"timeoutMinutes,omitempty"`
}

type RunService interface {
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
	PermissionService auth.PermissionService
	RunStore          stores.RunStore
	SessionStore      stores.SessionStore
	AgentVersionStore stores.AgentVersionStore
	Validator         validator.RunValidator
	AtomicExecutor    stores.AtomicExecutor
}

type runService struct {
	permissions        auth.PermissionService
	runsStore          stores.RunStore
	sessionsStore      stores.SessionStore
	agentVersionsStore stores.AgentVersionStore
	validator          validator.RunValidator
	atomicExecutor     stores.AtomicExecutor
}

func NewRunService(spec RunServiceSpec) RunService {
	return &runService{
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
			return nil
		}

		run, err = s.createPendingRun(txCtx, session, input, requestHash)
		if err != nil {
			return err
		}

		created = true
		return nil
	})
	if err != nil {
		return nil, false, err
	}

	return run, created, nil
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
