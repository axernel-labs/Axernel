package services

import (
	"context"
	"errors"
	"strings"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

var ErrInvalidAssignment = errors.New("invalid run assignment")

type RunService interface {
	Assign(ctx context.Context, runID string, assignment models.RunAssignment) (models.Run, bool, error)
	Get(ctx context.Context, runID string) (models.Run, error)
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
