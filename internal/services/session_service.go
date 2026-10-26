package services

import (
	"context"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	petname "github.com/dustinkirkland/golang-petname"
)

type CreateSessionInput struct {
	AgentVersionID string
	Name           string
}

type SessionService interface {
	Create(ctx context.Context, projectID string, input CreateSessionInput) (*models.Session, error)
	Get(ctx context.Context, projectID string, sessionID string) (*models.Session, error)
}

type SessionServiceSpec struct {
	PermissionService auth.PermissionService
	SessionStore      stores.SessionStore
	AgentVersionStore stores.AgentVersionStore
}

type sessionService struct {
	permissions        auth.PermissionService
	sessionsStore      stores.SessionStore
	agentVersionsStore stores.AgentVersionStore
}

func NewSessionService(spec SessionServiceSpec) SessionService {
	return &sessionService{
		permissions:        spec.PermissionService,
		sessionsStore:      spec.SessionStore,
		agentVersionsStore: spec.AgentVersionStore,
	}

}

func (s *sessionService) Create(
	ctx context.Context,
	projectID string,
	input CreateSessionInput,
) (*models.Session, error) {
	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		auth.ResourceSessions,
		"",
		auth.ActionCreate,
	); err != nil {
		return nil, err
	}

	if strings.TrimSpace(input.AgentVersionID) == "" {
		return nil, apperrors.InvalidRequest("Agent version ID is required.")
	}

	version, err := s.agentVersionsStore.GetForProject(ctx, projectID, input.AgentVersionID)
	if err != nil {
		return nil, err
	}

	name := input.Name
	if strings.TrimSpace(name) == "" {
		name = petname.Generate(2, "-")
	}

	return s.sessionsStore.Create(ctx, &models.Session{
		ProjectID:      projectID,
		AgentVersionID: version.ID,
		Name:           name,
	})
}

func (s *sessionService) Get(
	ctx context.Context,
	projectID string,
	sessionID string,
) (*models.Session, error) {
	session, err := s.sessionsStore.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	if session.ProjectID != projectID {
		return nil, apperrors.NotFound("Session not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(session.ProjectID),
		auth.ResourceSessions,
		session.ID,
		auth.ActionRead,
	); err != nil {
		return nil, err
	}

	return session, nil
}
