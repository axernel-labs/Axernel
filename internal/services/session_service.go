package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
	petname "github.com/dustinkirkland/golang-petname"
	"k8s.io/apimachinery/pkg/api/meta"
)

type MCPCredentialsInput = validator.MCPCredentialsInput

type CreateSessionInput struct {
	Metadata                  map[string]string
	MCPCredentials            []MCPCredentialsInput
	AgentVersionID            string
	ComputeProviderID         *string
	ComputeIdleTimeoutMinutes *int32
	CheckpointEnabled         *bool
	Name                      string
}

type SessionService interface {
	List(
		ctx context.Context,
		projectID string,
		metadataSelector string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.Session], error)

	InternalRecordRunnerSessionID(ctx context.Context, sessionID string, runnerSessionID string) error
	InternalRecordLatestCheckpoint(ctx context.Context, sessionID string, checkpointRunID string) error
	Create(ctx context.Context, projectID string, input CreateSessionInput) (*models.Session, error)
	Get(ctx context.Context, projectID string, sessionID string) (*models.Session, error)
}

type SessionServiceSpec struct {
	MCPCredentialsValidator    validator.MCPCredentialsValidator
	SessionMCPCredentialsStore stores.SessionMCPCredentialsStore
	SecretService              SecretService
	AtomicExecutor             stores.AtomicExecutor
	RunStore                   stores.RunStore
	PermissionService          auth.PermissionService
	SessionStore               stores.SessionStore
	AgentVersionStore          stores.AgentVersionStore
	OrganisationResolver       auth.OrganisationResolver
	ComputeProviderService     ComputeProviderService
}

type sessionService struct {
	mcpCredentialsValidator validator.MCPCredentialsValidator
	mcpCredentialsStore     stores.SessionMCPCredentialsStore
	secrets                 SecretService
	atomicExecutor          stores.AtomicExecutor
	runsStore               stores.RunStore
	permissions             auth.PermissionService
	sessionsStore           stores.SessionStore
	agentVersionsStore      stores.AgentVersionStore
	organisationResolver    auth.OrganisationResolver
	computeProviders        ComputeProviderService
}

func NewSessionService(spec SessionServiceSpec) SessionService {
	return &sessionService{
		mcpCredentialsValidator: spec.MCPCredentialsValidator,
		mcpCredentialsStore:     spec.SessionMCPCredentialsStore,
		secrets:                 spec.SecretService,
		atomicExecutor:          spec.AtomicExecutor,
		runsStore:               spec.RunStore,
		permissions:             spec.PermissionService,
		sessionsStore:           spec.SessionStore,
		agentVersionsStore:      spec.AgentVersionStore,
		organisationResolver:    spec.OrganisationResolver,
		computeProviders:        spec.ComputeProviderService,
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

	if err := validator.ValidateSessionMetadata(input.Metadata); err != nil {
		return nil, err
	}

	if strings.TrimSpace(input.AgentVersionID) == "" {
		return nil, apperrors.InvalidRequest("Agent version ID is required.")
	}

	version, err := s.agentVersionsStore.GetForProject(ctx, projectID, input.AgentVersionID)
	if err != nil {
		return nil, err
	}

	if err := s.mcpCredentialsValidator.Validate(
		ctx,
		projectID,
		version.Spec.MCPConnections,
		input.MCPCredentials,
	); err != nil {
		return nil, err
	}
	if err := s.checkMCPCredentialPermissions(ctx, projectID, input.MCPCredentials); err != nil {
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

	metadata := input.Metadata
	if metadata == nil {
		metadata = map[string]string{}
	}

	session := &models.Session{
		Metadata:                  metadata,
		ProjectID:                 projectID,
		AgentVersionID:            version.ID,
		ComputeProviderID:         provider.ID,
		ComputeIdleTimeoutMinutes: idleTimeout,
		CheckpointEnabled:         checkpointEnabled,
		Name:                      name,
	}

	return s.createSessionWithMCPCredentials(
		ctx,
		organisationID,
		session,
		version.Spec.MCPConnections,
		input.MCPCredentials,
	)
}

func (s *sessionService) List(
	ctx context.Context,
	projectID string,
	metadataSelector string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.Session], error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}

	access, err := s.permissions.ListAccess(ctx, auth.ProjectScope(projectID), auth.ResourceSessions)
	if err != nil {
		return nil, err
	}

	metadata, err := validator.ParseSessionMetadataSelector(metadataSelector)
	if err != nil {
		return nil, err
	}

	return s.sessionsStore.List(ctx, projectID, metadata, access, params)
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

func (s *sessionService) checkMCPCredentialPermissions(
	ctx context.Context,
	projectID string,
	suppliedCredentials []MCPCredentialsInput,
) error {
	for _, credentials := range suppliedCredentials {
		if credentials.AuthorizationID == nil {
			continue
		}

		if err := s.permissions.Check(
			ctx,
			auth.ProjectScope(projectID),
			auth.ResourceMCPAuthorizations,
			*credentials.AuthorizationID,
			auth.ActionExecute,
		); err != nil {
			return err
		}
	}

	return nil
}

func (s *sessionService) createSessionWithMCPCredentials(
	ctx context.Context,
	organisationID string,
	session *models.Session,
	agentMCPConnections []models.AgentMCPConnection,
	suppliedCredentials []MCPCredentialsInput,
) (*models.Session, error) {
	var createdSession *models.Session

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		createdSession, err = s.sessionsStore.Create(txCtx, session)
		if err != nil {
			return err
		}

		return s.createSessionMCPCredentials(
			txCtx,
			organisationID,
			createdSession.ID,
			agentMCPConnections,
			suppliedCredentials,
		)
	})
	if err != nil {
		return nil, err
	}

	return createdSession, nil
}

func (s *sessionService) createSessionMCPCredentials(
	ctx context.Context,
	organisationID string,
	sessionID string,
	agentMCPConnections []models.AgentMCPConnection,
	suppliedCredentials []MCPCredentialsInput,
) error {
	agentConnectionIDsByName := make(map[string]string, len(agentMCPConnections))
	for _, agentConnection := range agentMCPConnections {
		agentConnectionIDsByName[agentConnection.ConnectionName] = agentConnection.ConnectionID
	}

	for _, credentials := range suppliedCredentials {
		sessionCredentials := &models.SessionMCPCredentials{
			SessionID:       sessionID,
			ConnectionID:    agentConnectionIDsByName[credentials.ConnectionName],
			AuthorizationID: credentials.AuthorizationID,
		}

		if credentials.Headers != nil {
			secret, err := s.secrets.CreateInternal(
				ctx,
				&organisationID,
				fmt.Sprintf("session-%s-mcp-%s", sessionID, credentials.ConnectionName),
				models.SecretData(credentials.Headers),
			)
			if err != nil {
				return err
			}

			sessionCredentials.HeadersSecretID = &secret.ID
		}

		if _, err := s.mcpCredentialsStore.Create(ctx, sessionCredentials); err != nil {
			return err
		}
	}

	return nil
}
