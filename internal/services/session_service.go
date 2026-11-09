package services

import (
	"context"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	petname "github.com/dustinkirkland/golang-petname"
	"k8s.io/apimachinery/pkg/api/meta"
)

type CreateSessionInput struct {
	AgentVersionID            string
	ComputeProviderID         *string
	ComputeIdleTimeoutMinutes *int32
	CheckpointEnabled         *bool
	Name                      string
}

type SessionService interface {
	InternalRecordRunnerSessionID(ctx context.Context, sessionID string, runnerSessionID string) error
	InternalRecordLatestCheckpoint(ctx context.Context, sessionID string, checkpointRunID string) error
	Create(ctx context.Context, projectID string, input CreateSessionInput) (*models.Session, error)
	Get(ctx context.Context, projectID string, sessionID string) (*models.Session, error)
}

type SessionServiceSpec struct {
	RunStore               stores.RunStore
	PermissionService      auth.PermissionService
	SessionStore           stores.SessionStore
	AgentVersionStore      stores.AgentVersionStore
	OrganisationResolver   auth.OrganisationResolver
	ComputeProviderService ComputeProviderService
}

type sessionService struct {
	runsStore            stores.RunStore
	permissions          auth.PermissionService
	sessionsStore        stores.SessionStore
	agentVersionsStore   stores.AgentVersionStore
	organisationResolver auth.OrganisationResolver
	computeProviders     ComputeProviderService
}

func NewSessionService(spec SessionServiceSpec) SessionService {
	return &sessionService{
		runsStore:            spec.RunStore,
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

	idleTimeout, err := resolveSessionIdleTimeout(provider, input.ComputeIdleTimeoutMinutes)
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
		ProjectID:                 projectID,
		AgentVersionID:            version.ID,
		ComputeProviderID:         provider.ID,
		ComputeIdleTimeoutMinutes: idleTimeout,
		CheckpointEnabled:         checkpointEnabled,
		Name:                      name,
	})
}

func resolveSessionIdleTimeout(
	provider *models.ComputeProvider,
	override *int32,
) (*int32, error) {
	idleTimeout := provider.IdleTimeoutMinutes
	if override != nil {
		idleTimeout = override
	}
	if idleTimeout == nil {
		return nil, nil
	}

	minutes := *idleTimeout
	switch {
	case minutes < 0:
		return nil, apperrors.InvalidRequest(
			"Compute idle timeout must be nonnegative.",
		)
	case minutes > 0 &&
		provider.MaxLifetimeMinutes != nil &&
		minutes >= *provider.MaxLifetimeMinutes:
		return nil, apperrors.InvalidRequest(
			"Compute idle timeout must be less than the provider's maximum lifetime.",
		)
	default:
		return &minutes, nil
	}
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

func (s *sessionService) InternalRecordLatestCheckpoint(
	ctx context.Context,
	sessionID string,
	checkpointRunID string,
) error {
	run, err := s.runsStore.Get(ctx, checkpointRunID)
	if err != nil {
		return err
	}

	if run.SessionID != sessionID {
		return apperrors.InvalidRequest("Checkpoint run must belong to the session.")
	}
	if !meta.IsStatusConditionTrue(run.Status.Conditions, models.RunCheckpointPublishedCondition) {
		return apperrors.InvalidRequest("Run checkpoint has not been durably retained.")
	}
	if run.Status.Checkpoint == nil ||
		run.Status.Checkpoint.StorageKey == "" ||
		run.Status.Checkpoint.RunnerSessionID == "" {
		return apperrors.InvalidRequest("Run checkpoint is missing its recovery metadata.")
	}

	session, err := s.sessionsStore.Get(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.Status.LatestCheckpointRunID != nil &&
		*session.Status.LatestCheckpointRunID == checkpointRunID {
		return nil
	}

	return s.sessionsStore.SetLatestCheckpointRun(ctx, sessionID, checkpointRunID)
}

func (s *sessionService) InternalRecordRunnerSessionID(
	ctx context.Context,
	sessionID string,
	runnerSessionID string,
) error {
	session, err := s.sessionsStore.Get(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.Status.RunnerSessionID != nil && *session.Status.RunnerSessionID == runnerSessionID {
		return nil
	}
	return s.sessionsStore.SetRunnerSessionID(ctx, sessionID, runnerSessionID)
}
