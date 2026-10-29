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
	AgentVersionID    string
	ComputeProviderID *string
	CheckpointEnabled *bool
	Name              string
}

type SessionService interface {
	Create(ctx context.Context, projectID string, input CreateSessionInput) (*models.Session, error)
	Get(ctx context.Context, projectID string, sessionID string) (*models.Session, error)
}

type SessionServiceSpec struct {
	PermissionService      auth.PermissionService
	SessionStore           stores.SessionStore
	AgentVersionStore      stores.AgentVersionStore
	OrganisationResolver   auth.OrganisationResolver
	ComputeProviderService ComputeProviderService
}

type sessionService struct {
	permissions          auth.PermissionService
	sessionsStore        stores.SessionStore
	agentVersionsStore   stores.AgentVersionStore
	organisationResolver auth.OrganisationResolver
	computeProviders     ComputeProviderService
}

func NewSessionService(spec SessionServiceSpec) SessionService {
	return &sessionService{
		permissions:          spec.PermissionService,
		sessionsStore:        spec.SessionStore,
		agentVersionsStore:   spec.AgentVersionStore,
		organisationResolver: spec.OrganisationResolver,
		computeProviders:     spec.ComputeProviderService,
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

	organisationID, err := s.organisationResolver.OrganisationID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	provider, err := s.computeProviders.ResolveForOrganisation(ctx, organisationID, input.ComputeProviderID)
	if err != nil {
		return nil, err
	}

	name := input.Name
	if strings.TrimSpace(name) == "" {
		name = petname.Generate(2, "-")
	}

	checkpointEnabled := true
	if input.CheckpointEnabled != nil {
		checkpointEnabled = *input.CheckpointEnabled
	}

	return s.sessionsStore.Create(ctx, &models.Session{
		ProjectID:         projectID,
		AgentVersionID:    version.ID,
		ComputeProviderID: provider.ID,
		CheckpointEnabled: checkpointEnabled,
		Name:              name,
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
