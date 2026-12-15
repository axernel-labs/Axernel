package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/axernel-labs/axernel/internal/auth"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/internal/validator"
	petname "github.com/dustinkirkland/golang-petname"
	"github.com/samber/lo"
	"k8s.io/apimachinery/pkg/api/meta"
)

type MCPCredentialsInput = validator.MCPCredentialsInput

type CreateSessionInput struct {
	Metadata                  map[string]string
	MCPCredentials            []MCPCredentialsInput
	Attachments               []AttachmentInput
	Secrets                   map[string]string
	AgentVersionID            string
	ComputeProviderID         *string
	ComputeIdleTimeoutMinutes *int32
	CheckpointEnabled         *bool
	Name                      string
}

type SessionActivity struct {
	State           models.SessionState
	LatestRunID     *string
	RequiredActions []SessionRequiredAction
}

type SessionRequiredAction struct {
	InputRequest *SessionInputRequest
}

type SessionInputRequest struct {
	RunID     string
	Questions []models.RunQuestion
}

type SessionWithActivity struct {
	Session     models.Session
	Activity    SessionActivity
	MCPDefaults []models.SessionMCPCredentials
}

type ListSessionsInput struct {
	MetadataSelector string
	StateSelector    string
	AgentID          string
	Search           string
	Sort             string
}

type SessionService interface {
	List(
		ctx context.Context,
		projectID string,
		input ListSessionsInput,
		params stores.ListParams,
	) (*stores.PaginatedResult[SessionWithActivity], error)

	InternalRecordRunnerSessionID(ctx context.Context, sessionID string, runnerSessionID string) error
	InternalRecordLatestCheckpoint(ctx context.Context, sessionID string, checkpointRunID string) error
	Create(ctx context.Context, projectID string, input CreateSessionInput) (*SessionWithActivity, error)
	Get(ctx context.Context, projectID string, sessionID string) (*SessionWithActivity, error)
	GetUsage(ctx context.Context, projectID string, sessionID string) (*models.SessionUsage, error)
	Close(ctx context.Context, projectID string, sessionID string) (*SessionWithActivity, error)
}

type SessionServiceSpec struct {
	MCPCredentialsValidator    validator.MCPCredentialsValidator
	SessionMCPCredentialsStore stores.SessionMCPCredentialsStore
	SecretService              SecretService
	AtomicExecutor             stores.AtomicExecutor
	RunStore                   stores.RunStore
	RunUsageStore              stores.RunUsageStore
	PermissionService          auth.PermissionService
	SessionStore               stores.SessionStore
	AgentVersionStore          stores.AgentVersionStore
	EnvironmentVersionStore    stores.EnvironmentVersionStore
	OrganisationResolver       auth.OrganisationResolver
	ComputeProviderService     ComputeProviderService
	ComputeInstanceService     ComputeInstanceService
	FileService                FileService
}

type sessionService struct {
	mcpCredentialsValidator  validator.MCPCredentialsValidator
	mcpCredentialsStore      stores.SessionMCPCredentialsStore
	secrets                  SecretService
	atomicExecutor           stores.AtomicExecutor
	runsStore                stores.RunStore
	runUsageStore            stores.RunUsageStore
	permissions              auth.PermissionService
	sessionsStore            stores.SessionStore
	agentVersionsStore       stores.AgentVersionStore
	environmentVersionsStore stores.EnvironmentVersionStore
	organisationResolver     auth.OrganisationResolver
	computeProviders         ComputeProviderService
	computeInstances         ComputeInstanceService
	files                    FileService
}

func NewSessionService(spec SessionServiceSpec) SessionService {
	return &sessionService{
		mcpCredentialsValidator:  spec.MCPCredentialsValidator,
		mcpCredentialsStore:      spec.SessionMCPCredentialsStore,
		secrets:                  spec.SecretService,
		atomicExecutor:           spec.AtomicExecutor,
		runsStore:                spec.RunStore,
		runUsageStore:            spec.RunUsageStore,
		permissions:              spec.PermissionService,
		sessionsStore:            spec.SessionStore,
		agentVersionsStore:       spec.AgentVersionStore,
		environmentVersionsStore: spec.EnvironmentVersionStore,
		organisationResolver:     spec.OrganisationResolver,
		computeProviders:         spec.ComputeProviderService,
		computeInstances:         spec.ComputeInstanceService,
		files:                    spec.FileService,
	}

}

func (s *sessionService) Create(
	ctx context.Context,
	projectID string,
	input CreateSessionInput,
) (*SessionWithActivity, error) {
	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		"",
		auth.SessionCreate,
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

	if err := validator.ValidateAttachments(input.Attachments); err != nil {
		return nil, err
	}
	attachments, err := s.files.ResolveAttachmentsForProject(ctx, projectID, input.Attachments)
	if err != nil {
		return nil, err
	}

	environment, err := s.environmentVersionsStore.Get(ctx, version.EnvironmentVersionID)
	if err != nil {
		return nil, err
	}
	if err := validator.ValidateSessionSecrets(input.Secrets, environment.Spec.Variables); err != nil {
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
		Attachments:               attachments,
		ProjectID:                 projectID,
		AgentID:                   version.AgentID,
		AgentVersionID:            version.ID,
		ComputeProviderID:         provider.ID,
		ComputeIdleTimeoutMinutes: idleTimeout,
		CheckpointEnabled:         checkpointEnabled,
		Name:                      name,
	}

	created, err := s.createSessionWithCredentials(
		ctx,
		organisationID,
		session,
		version.Spec.MCPConnections,
		input.MCPCredentials,
		input.Secrets,
	)
	if err != nil {
		return nil, err
	}

	return &SessionWithActivity{Session: *created, Activity: sessionActivity(*created, nil)}, nil
}

func (s *sessionService) List(
	ctx context.Context,
	projectID string,
	input ListSessionsInput,
	params stores.ListParams,
) (*stores.PaginatedResult[SessionWithActivity], error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}

	access, err := s.permissions.ListAccess(ctx, auth.ProjectScope(projectID), auth.ResourceSessions)
	if err != nil {
		return nil, err
	}

	metadata, err := validator.ParseSessionMetadataSelector(input.MetadataSelector)
	if err != nil {
		return nil, err
	}

	states, err := validator.ParseSessionStateSelector(input.StateSelector)
	if err != nil {
		return nil, err
	}

	search, err := validator.ParseSessionSearch(input.Search)
	if err != nil {
		return nil, err
	}

	sort, err := validator.ParseSessionSort(input.Sort)
	if err != nil {
		return nil, err
	}

	sessions, err := s.sessionsStore.List(
		ctx,
		projectID,
		stores.SessionListFilter{
			Metadata: metadata,
			States:   states,
			AgentID:  input.AgentID,
			Search:   search,
			Sort:     sort,
		},
		access,
		params,
	)
	if err != nil {
		return nil, err
	}

	items, err := s.loadActivities(ctx, sessions.Items)
	if err != nil {
		return nil, err
	}

	return &stores.PaginatedResult[SessionWithActivity]{
		Items:      items,
		Total:      sessions.Total,
		Page:       sessions.Page,
		PageSize:   sessions.PageSize,
		TotalPages: sessions.TotalPages,
	}, nil
}

func (s *sessionService) Get(
	ctx context.Context,
	projectID string,
	sessionID string,
) (*SessionWithActivity, error) {
	session, err := s.getAuthorized(ctx, projectID, sessionID, auth.SessionRead)
	if err != nil {
		return nil, err
	}

	items, err := s.loadActivities(ctx, []models.Session{*session})
	if err != nil {
		return nil, err
	}

	defaults, err := s.mcpCredentialsStore.ListForSession(ctx, session.ID)
	if err != nil {
		return nil, err
	}

	items[0].MCPDefaults = defaults
	return &items[0], nil
}

func (s *sessionService) GetUsage(
	ctx context.Context,
	projectID string,
	sessionID string,
) (*models.SessionUsage, error) {
	if _, err := s.getAuthorized(ctx, projectID, sessionID, auth.SessionRead); err != nil {
		return nil, err
	}
	return s.runUsageStore.SummarizeForSession(ctx, sessionID)
}

func (s *sessionService) getAuthorized(
	ctx context.Context,
	projectID, sessionID string,
	permission auth.Permission,
) (*models.Session, error) {
	session, err := s.sessionsStore.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session.ProjectID != projectID {
		return nil, apperrors.NotFound("Session not found.")
	}
	if err := s.permissions.Check(ctx, auth.ProjectScope(session.ProjectID), session.ID, permission); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *sessionService) Close(ctx context.Context, projectID string, sessionID string) (*SessionWithActivity, error) {
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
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
			session.ID,
			auth.SessionClose,
		); err != nil {
			return err
		}
		if session.ClosedAt != nil {
			return nil
		}

		unfinished, err := s.runsStore.HasUnfinishedRun(txCtx, session.ID)
		if err != nil {
			return err
		}
		if unfinished {
			return apperrors.SessionHasUnfinishedRun(session.ID)
		}

		if err := s.sessionsStore.SetClosedAt(txCtx, session.ID, time.Now().UTC()); err != nil {
			return err
		}
		if err := s.deleteSessionSecrets(txCtx, session); err != nil {
			return err
		}
		if session.Status.CurrentComputeInstanceID == nil {
			return nil
		}
		return s.computeInstances.InternalRequestDeletionIfUnclaimed(txCtx, *session.Status.CurrentComputeInstanceID)
	})
	if err != nil {
		return nil, err
	}

	session, err := s.sessionsStore.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	items, err := s.loadActivities(ctx, []models.Session{*session})
	if err != nil {
		return nil, err
	}
	return &items[0], nil
}

func (s *sessionService) loadActivities(
	ctx context.Context,
	sessions []models.Session,
) ([]SessionWithActivity, error) {
	if len(sessions) == 0 {
		return []SessionWithActivity{}, nil
	}

	sessionIDs := lo.Map(sessions, func(session models.Session, _ int) string { return session.ID })

	latestRuns, err := s.runsStore.ListLatestForSessions(ctx, sessionIDs)
	if err != nil {
		return nil, err
	}

	latestRunBySession := lo.KeyBy(lo.ToSlicePtr(latestRuns), func(run *models.Run) string { return run.SessionID })

	return lo.Map(sessions, func(session models.Session, _ int) SessionWithActivity {
		return SessionWithActivity{
			Session:  session,
			Activity: sessionActivity(session, latestRunBySession[session.ID]),
		}
	}), nil
}

// Keep in sync with sessionStateIsOneOf in pgstore/session_store.go, which filters lists by the same rules.
func sessionActivity(session models.Session, latestRun *models.Run) SessionActivity {
	switch {
	case session.ClosedAt != nil:
		return SessionActivity{State: models.SessionStateClosed, LatestRunID: latestRunID(latestRun)}
	case latestRun == nil:
		return SessionActivity{State: models.SessionStateIdle}
	case !latestRun.Status.IsCompleted():
		return SessionActivity{State: models.SessionStateRunning, LatestRunID: &latestRun.ID}
	case latestRun.Status.AwaitsReply():
		return SessionActivity{
			State:       models.SessionStateRequiresAction,
			LatestRunID: &latestRun.ID,
			RequiredActions: []SessionRequiredAction{{
				InputRequest: &SessionInputRequest{
					RunID:     latestRun.ID,
					Questions: latestRun.Status.Submission.NeedsInput.Questions,
				},
			}},
		}
	default:
		return SessionActivity{State: models.SessionStateIdle, LatestRunID: &latestRun.ID}
	}
}

func latestRunID(latestRun *models.Run) *string {
	if latestRun == nil {
		return nil
	}
	return &latestRun.ID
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

func (s *sessionService) deleteSessionSecrets(ctx context.Context, session *models.Session) error {
	credentials, err := s.mcpCredentialsStore.ListForSession(ctx, session.ID)
	if err != nil {
		return err
	}

	var secretIDs []string
	for _, credential := range credentials {
		if credential.HeadersSecretID != nil {
			secretIDs = append(secretIDs, *credential.HeadersSecretID)
		}
	}
	if session.SecretID != nil {
		secretIDs = append(secretIDs, *session.SecretID)
	}
	if len(secretIDs) == 0 {
		return nil
	}

	organisationID, err := s.organisationResolver.OrganisationID(ctx, session.ProjectID)
	if err != nil {
		return err
	}
	for _, secretID := range secretIDs {
		if err := s.secrets.DeleteInternal(ctx, &organisationID, secretID); err != nil {
			return err
		}
	}
	return nil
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
			*credentials.AuthorizationID,
			auth.MCPAuthorizationExecute,
		); err != nil {
			return err
		}
	}

	return nil
}

func (s *sessionService) createSessionWithCredentials(
	ctx context.Context,
	organisationID string,
	session *models.Session,
	agentMCPConnections []models.AgentMCPConnection,
	suppliedCredentials []MCPCredentialsInput,
	secrets map[string]string,
) (*models.Session, error) {
	var createdSession *models.Session

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if len(secrets) > 0 {
			secret, err := s.secrets.CreateInternal(
				txCtx,
				&organisationID,
				"session-secrets",
				models.SecretData(secrets),
			)
			if err != nil {
				return err
			}
			session.SecretID = &secret.ID
		}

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
