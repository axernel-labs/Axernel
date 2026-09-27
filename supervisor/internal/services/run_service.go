package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

var ErrInvalidAssignment = errors.New("invalid run assignment")
var ErrInvalidSessionID = errors.New("runner session ID is empty")
var ErrSessionMismatch = errors.New("runner session ID does not match the assignment")

type RunService interface {
	Assign(ctx context.Context, runID string, assignment models.RunAssignment) (models.Run, bool, error)
	Get(ctx context.Context, runID string) (models.Run, error)
	RecordSessionReady(ctx context.Context, runID, sessionID string) error
	RecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error
}

type runService struct {
	store stores.RunStore
}

func NewRunService(store stores.RunStore) RunService {
	return &runService{store: store}
}

func (s *runService) Assign(ctx context.Context, runID string, assignment models.RunAssignment) (models.Run, bool, error) {
	if strings.TrimSpace(runID) == "" || !credentialsPresent(assignment) {
		return models.Run{}, false, ErrInvalidAssignment
	}
	if assignment.Spec.Input.Reply != nil && assignment.Spec.SessionID == nil {
		return models.Run{}, false, ErrInvalidAssignment
	}
	if _, reserved := assignment.Spec.MCPServers[models.SubmissionMCPServerName]; reserved {
		return models.Run{}, false, ErrInvalidAssignment
	}
	run := models.Run{
		ID:     runID,
		Spec:   assignment.Spec,
		Status: models.RunStatus{Phase: models.RunPreparing},
	}
	return s.store.Create(ctx, run)
}

func (s *runService) Get(ctx context.Context, runID string) (models.Run, error) {
	return s.store.Get(ctx, runID)
}

func (s *runService) RecordSessionReady(ctx context.Context, runID, sessionID string) error {
	if strings.TrimSpace(sessionID) == "" {
		return ErrInvalidSessionID
	}
	run, err := s.store.Get(ctx, runID)
	if err != nil {
		return err
	}
	if run.Spec.SessionID != nil && *run.Spec.SessionID != sessionID {
		return ErrSessionMismatch
	}
	return s.store.RecordSessionReady(ctx, runID, sessionID)
}

func (s *runService) RecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error {
	return s.store.RecordExecutionStarted(ctx, runID, startedAt)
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
	for _, server := range assignment.Spec.MCPServers {
		if (server.Remote == nil) == (server.Stdio == nil) {
			return false
		}
		if server.Remote != nil {
			for _, ref := range server.Remote.Headers {
				if values[ref.CredentialRef] == "" {
					return false
				}
			}
			continue
		}
		for _, ref := range server.Stdio.Environment {
			if values[ref.CredentialRef] == "" {
				return false
			}
		}
	}
	return true
}
