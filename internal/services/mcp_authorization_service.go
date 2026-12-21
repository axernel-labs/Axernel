package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/axernel-labs/axernel/internal/auth"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/gateway/bifrost"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/internal/validator"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type CreateMCPAuthorizationInput struct {
	Name    string
	Headers map[string]string
}

type MCPAuthorizationConnectResult struct {
	AuthorizationURL string
	ExpiresAt        time.Time
}

type MCPOAuthGateway interface {
	GetMCPOAuthClientMetadata(ctx context.Context) (json.RawMessage, error)
	ForwardMCPOAuthCallback(ctx context.Context, rawQuery string) (bifrost.MCPOAuthCallbackResult, error)

	CancelPendingAuthorization(
		ctx context.Context,
		oauthConfigID string,
	) (completed bool, err error)

	DeleteConnectedAuthorization(
		ctx context.Context,
		registrationID string,
	) (completed bool, err error)

	StartMCPOAuth(
		ctx context.Context,
		input bifrost.StartMCPOAuthRequest,
	) (*bifrost.MCPOAuthFlowResponse, error)

	GetMCPOAuthStatus(
		ctx context.Context,
		oauthConfigID string,
	) (*bifrost.MCPOAuthStatusResponse, error)

	CompleteMCPOAuth(
		ctx context.Context,
		oauthConfigID string,
	) error

	RefreshMCPRegistrationTools(
		ctx context.Context,
		registrationID string,
	) error
}

type headerVerificationSnapshot struct {
	Authorization *models.MCPAuthorization
	Headers       models.SecretData
}

type MCPAuthorizationService interface {
	GetOAuthClientMetadata(ctx context.Context) (json.RawMessage, error)
	ForwardOAuthCallback(ctx context.Context, rawQuery string) (bifrost.MCPOAuthCallbackResult, error)

	Delete(ctx context.Context, projectID string, authorizationID string) (completed bool, err error)

	Create(
		ctx context.Context,
		projectID string,
		connectionID string,
		input CreateMCPAuthorizationInput,
	) (*models.MCPAuthorization, error)

	Connect(
		ctx context.Context,
		projectID string,
		authorizationID string,
	) (*MCPAuthorizationConnectResult, error)

	ReplaceHeaders(
		ctx context.Context,
		projectID string,
		authorizationID string,
		headers map[string]string,
	) (*models.MCPAuthorization, error)

	Verify(
		ctx context.Context,
		projectID string,
		authorizationID string,
	) (*models.MCPAuthorization, error)

	Get(
		ctx context.Context,
		projectID string,
		authorizationID string,
	) (*models.MCPAuthorization, error)

	List(
		ctx context.Context,
		projectID string,
		connectionID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.MCPAuthorization], error)
}

type MCPAuthorizationServiceSpec struct {
	PermissionService    auth.PermissionService
	AuthorizationsStore  stores.MCPAuthorizationStore
	RunsStore            stores.RunStore
	ConnectionsStore     stores.MCPConnectionStore
	ConnectionService    MCPConnectionService
	OrganisationResolver auth.OrganisationResolver
	SecretService        SecretService
	Validator            validator.MCPAuthorizationValidator
	AtomicExecutor       stores.AtomicExecutor
	OAuthGateway         MCPOAuthGateway
	GatewayEnabled       bool
}

type mcpAuthorizationService struct {
	permissions          auth.PermissionService
	authorizationsStore  stores.MCPAuthorizationStore
	runsStore            stores.RunStore
	connectionsStore     stores.MCPConnectionStore
	connections          MCPConnectionService
	organisationResolver auth.OrganisationResolver
	secrets              SecretService
	validator            validator.MCPAuthorizationValidator
	atomicExecutor       stores.AtomicExecutor
	oauthGateway         MCPOAuthGateway
	gatewayEnabled       bool
}

func NewMCPAuthorizationService(
	spec MCPAuthorizationServiceSpec,
) MCPAuthorizationService {
	return &mcpAuthorizationService{
		permissions:          spec.PermissionService,
		authorizationsStore:  spec.AuthorizationsStore,
		runsStore:            spec.RunsStore,
		connectionsStore:     spec.ConnectionsStore,
		connections:          spec.ConnectionService,
		organisationResolver: spec.OrganisationResolver,
		secrets:              spec.SecretService,
		validator:            spec.Validator,
		atomicExecutor:       spec.AtomicExecutor,
		oauthGateway:         spec.OAuthGateway,
		gatewayEnabled:       spec.GatewayEnabled,
	}
}

func (s *mcpAuthorizationService) Create(
	ctx context.Context,
	projectID string,
	connectionID string,
	input CreateMCPAuthorizationInput,
) (*models.MCPAuthorization, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}
	if strings.TrimSpace(connectionID) == "" {
		return nil, apperrors.InvalidRequest("MCP connection ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		"",
		auth.MCPAuthorizationCreate,
	); err != nil {
		return nil, err
	}

	authorization := &models.MCPAuthorization{
		ProjectID:    projectID,
		ConnectionID: connectionID,
		Name:         input.Name,
		Revision:     1,
	}
	var connection *models.MCPConnection

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.validator.Validate(txCtx, *authorization, input.Headers); err != nil {
			return err
		}

		var err error
		connection, err = s.connectionsStore.Get(txCtx, connectionID)
		if err != nil {
			return err
		}

		if connection.Authentication.Type == models.MCPAuthenticationHeaders {
			secret, err := s.createHeaderSecret(txCtx, authorization, input.Headers)
			if err != nil {
				return err
			}
			authorization.CredentialSecretID = &secret.ID
		}

		setVerificationPending(authorization)

		created, err := s.authorizationsStore.Create(txCtx, authorization)
		if err != nil {
			return err
		}

		authorization = created
		return nil
	})
	if err != nil {
		return nil, err
	}

	switch connection.Authentication.Type {
	case models.MCPAuthenticationHeaders:
		return s.verifyHeaderAuthorization(ctx, authorization.ID)
	case models.MCPAuthenticationOAuth:
		return authorization, nil
	default:
		return nil, apperrors.InvalidRequest("This MCP connection does not support authorization.")
	}
}

func (s *mcpAuthorizationService) Delete(
	ctx context.Context,
	projectID string,
	authorizationID string,
) (bool, error) {
	if strings.TrimSpace(projectID) == "" {
		return false, apperrors.InvalidRequest("Project ID is required.")
	}
	if strings.TrimSpace(authorizationID) == "" {
		return false, apperrors.InvalidRequest("MCP authorization ID is required.")
	}
	if err := s.permissions.Check(
		ctx, auth.ProjectScope(projectID), authorizationID, auth.MCPAuthorizationDelete,
	); err != nil {
		return false, err
	}

	mcpAuth, alreadyDeleted, err := s.recordAuthorizationDeletionIntent(ctx, projectID, authorizationID)
	if err != nil {
		return false, err
	}
	if alreadyDeleted {
		return true, nil
	}

	connection, err := s.connectionsStore.Get(ctx, mcpAuth.ConnectionID)
	if err != nil {
		return false, err
	}
	if connection.Authentication.Type == models.MCPAuthenticationOAuth {
		completed, err := s.cleanupAuthorizationOAuth(ctx, mcpAuth)
		if err != nil {
			return false, err
		}
		if !completed {
			return false, nil
		}
	}

	if err := s.deleteAuthorizationSecretAndSoftDelete(ctx, mcpAuth); err != nil {
		return false, err
	}
	return true, nil
}

func (s *mcpAuthorizationService) recordAuthorizationDeletionIntent(
	ctx context.Context,
	projectID string,
	authorizationID string,
) (
	mcpAuth *models.MCPAuthorization,
	alreadyDeleted bool,
	err error,
) {
	err = s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.authorizationsStore.GetForUpdate(txCtx, authorizationID)
		if apperrors.IsNotFound(err) {
			alreadyDeleted = true
			return nil
		}
		if err != nil {
			return err
		}
		if current.ProjectID != projectID {
			return apperrors.NotFound("MCP authorization was not found.")
		}

		if current.DeletionTimestamp == nil {
			if err := s.recordDeletionTimestampIfUnused(txCtx, current); err != nil {
				return err
			}
		}

		mcpAuth = current
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return mcpAuth, alreadyDeleted, nil
}

func (s *mcpAuthorizationService) recordDeletionTimestampIfUnused(
	ctx context.Context,
	mcpAuth *models.MCPAuthorization,
) error {
	inUse, err := s.runsStore.HasUnfinishedRunUsingMCPAuthorization(ctx, mcpAuth.ID)
	if err != nil {
		return err
	}
	if inUse {
		return apperrors.MCPAuthorizationInUse(mcpAuth.ID)
	}

	requestedAt := time.Now().UTC()
	if err := s.authorizationsStore.UpdateDeletionTimestamp(ctx, mcpAuth.ID, requestedAt); err != nil {
		return err
	}
	mcpAuth.DeletionTimestamp = &requestedAt
	return nil
}

func (s *mcpAuthorizationService) cleanupAuthorizationOAuth(
	ctx context.Context,
	mcpAuth *models.MCPAuthorization,
) (bool, error) {
	if flow := mcpAuth.Status.OAuthFlow; flow != nil {
		completed, err := s.oauthGateway.CancelPendingAuthorization(ctx, flow.OAuthConfigID)
		if err != nil {
			return false, err
		}
		if !completed {
			return false, nil
		}
	}
	if mcpAuth.Status.GatewayRegistrationID != "" {
		return s.oauthGateway.DeleteConnectedAuthorization(ctx, mcpAuth.Status.GatewayRegistrationID)
	}
	return true, nil
}

func (s *mcpAuthorizationService) deleteAuthorizationSecretAndSoftDelete(
	ctx context.Context,
	mcpAuth *models.MCPAuthorization,
) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.authorizationsStore.GetForUpdate(txCtx, mcpAuth.ID)
		if apperrors.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}

		if current.CredentialSecretID != nil {
			organisationID, err := s.organisationResolver.OrganisationID(txCtx, current.ProjectID)
			if err != nil {
				return err
			}
			if err := s.authorizationsStore.ClearCredentialSecret(txCtx, current.ID); err != nil {
				return err
			}
			if err := s.secrets.DeleteInternal(txCtx, &organisationID, *current.CredentialSecretID); err != nil {
				return err
			}
		}

		return s.authorizationsStore.SoftDelete(txCtx, current.ID, time.Now().UTC())
	})
}

func (s *mcpAuthorizationService) GetOAuthClientMetadata(ctx context.Context) (json.RawMessage, error) {
	if !s.gatewayEnabled {
		return nil, apperrors.NotFound("MCP OAuth is not available.")
	}
	return s.oauthGateway.GetMCPOAuthClientMetadata(ctx)
}

func (s *mcpAuthorizationService) ForwardOAuthCallback(ctx context.Context, rawQuery string) (bifrost.MCPOAuthCallbackResult, error) {
	if !s.gatewayEnabled {
		return "", apperrors.NotFound("MCP OAuth is not available.")
	}
	return s.oauthGateway.ForwardMCPOAuthCallback(ctx, rawQuery)
}

func (s *mcpAuthorizationService) Connect(
	ctx context.Context,
	projectID string,
	authorizationID string,
) (*MCPAuthorizationConnectResult, error) {
	mcpAuth, err := s.getMCPAuthorizationForProject(ctx, projectID, authorizationID)
	if err != nil {
		return nil, err
	}

	if err := checkMCPAuthorizationNotDeleting(mcpAuth); err != nil {
		return nil, err
	}

	if err := s.checkAuthorizationCredentialPermissions(ctx, mcpAuth); err != nil {
		return nil, err
	}

	connection, err := s.connectionsStore.Get(ctx, mcpAuth.ConnectionID)
	if err != nil {
		return nil, err
	}

	if connection.Authentication.Type != models.MCPAuthenticationOAuth {
		return nil, apperrors.InvalidRequest("Connect is supported only for OAuth MCP connections.")
	}
	if !s.gatewayEnabled {
		return nil, apperrors.InvalidRequest("OAuth MCP authorization requires the gateway.")
	}
	if mcpAuth.Status.GatewayRegistrationID != "" {
		return nil, apperrors.MCPAuthorizationAlreadyConnected(mcpAuth.ID)
	}

	pendingFlow := mcpAuth.Status.OAuthFlow
	if pendingFlow != nil {
		if err := s.checkOAuthFlowCanBeReplaced(ctx, pendingFlow); err != nil {
			return nil, err
		}
	}

	configuration, err := s.resolveOAuthClientConfiguration(ctx, connection)
	if err != nil {
		return nil, err
	}

	flow, err := s.oauthGateway.StartMCPOAuth(ctx, bifrost.StartMCPOAuthRequest{
		RegistrationName: models.MCPOAuthRegistrationName(mcpAuth.ID),
		EndpointURL:      connection.EndpointURL,
		AllowedTools:     []string{"*"},
		Configuration:    configuration,
	})
	if bifrost.IsPrivateAddressBlocked(err) {
		return nil, apperrors.MCPOAuthAddressBlocked(err)
	}
	if bifrost.IsRejected(err) || bifrost.IsServerError(err) {
		return nil, apperrors.MCPOAuthStartFailed(err)
	}
	if err != nil {
		return nil, err
	}

	savedFlow, err := s.recordPendingOAuthFlow(ctx, mcpAuth, flow)
	if err != nil {
		return nil, err
	}

	return oauthConnectResult(savedFlow), nil
}

func (s *mcpAuthorizationService) ReplaceHeaders(
	ctx context.Context,
	projectID string,
	authorizationID string,
	headers map[string]string,
) (*models.MCPAuthorization, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}
	if strings.TrimSpace(authorizationID) == "" {
		return nil, apperrors.InvalidRequest("MCP authorization ID is required.")
	}

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		authorization, err := s.authorizationsStore.GetForUpdate(txCtx, authorizationID)
		if err != nil {
			return err
		}
		if authorization.ProjectID != projectID {
			return apperrors.NotFound("MCP authorization was not found.")
		}

		if err := checkMCPAuthorizationNotDeleting(authorization); err != nil {
			return err
		}

		if err := s.checkAuthorizationCredentialPermissions(txCtx, authorization); err != nil {
			return err
		}

		connection, err := s.connectionsStore.Get(txCtx, authorization.ConnectionID)
		if err != nil {
			return err
		}
		if err := s.validateHeaderReplacement(txCtx, authorization, connection, headers); err != nil {
			return err
		}

		if err := s.secrets.UpdateInternal(
			txCtx,
			&connection.OrgID,
			*authorization.CredentialSecretID,
			models.SecretData(headers),
		); err != nil {
			return err
		}

		authorization.Revision++
		setVerificationPending(authorization)

		// safe coz we hold the lock on this mcp authorisation row.
		return s.authorizationsStore.UpdateRevisionAndStatus(txCtx, authorization)
	})
	if err != nil {
		return nil, err
	}

	return s.verifyHeaderAuthorization(ctx, authorizationID)
}

func (s *mcpAuthorizationService) Verify(
	ctx context.Context,
	projectID string,
	authorizationID string,
) (*models.MCPAuthorization, error) {
	authorization, err := s.getMCPAuthorizationForProject(ctx, projectID, authorizationID)
	if err != nil {
		return nil, err
	}

	if err := checkMCPAuthorizationNotDeleting(authorization); err != nil {
		return nil, err
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(authorization.ProjectID),
		authorization.ID,
		auth.MCPAuthorizationExecute,
	); err != nil {
		return nil, err
	}

	connection, err := s.connectionsStore.Get(ctx, authorization.ConnectionID)
	if err != nil {
		return nil, err
	}
	switch connection.Authentication.Type {
	case models.MCPAuthenticationHeaders:
		return s.verifyHeaderAuthorization(ctx, authorization.ID)
	case models.MCPAuthenticationOAuth:
		return s.verifyOAuthAuthorization(ctx, authorization)
	default:
		return nil, apperrors.InvalidRequest("This MCP connection does not support authorization.")
	}
}

func (s *mcpAuthorizationService) Get(
	ctx context.Context,
	projectID string,
	authorizationID string,
) (*models.MCPAuthorization, error) {
	authorization, err := s.getMCPAuthorizationForProject(ctx, projectID, authorizationID)
	if err != nil {
		return nil, err
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(authorization.ProjectID),
		authorization.ID,
		auth.MCPAuthorizationRead,
	); err != nil {
		return nil, err
	}

	return authorization, nil
}

func (s *mcpAuthorizationService) List(
	ctx context.Context,
	projectID string,
	connectionID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.MCPAuthorization], error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}
	if strings.TrimSpace(connectionID) == "" {
		return nil, apperrors.InvalidRequest("MCP connection ID is required.")
	}

	access, err := s.permissions.ListAccess(
		ctx,
		auth.ProjectScope(projectID),
		auth.ResourceMCPAuthorizations,
	)
	if err != nil {
		return nil, err
	}

	organisationID, err := s.organisationResolver.OrganisationID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	connection, err := s.connectionsStore.Get(ctx, connectionID)
	if err != nil {
		return nil, err
	}
	if connection.OrgID != organisationID {
		return nil, apperrors.NotFound("MCP connection was not found.")
	}

	return s.authorizationsStore.List(
		ctx,
		projectID,
		connectionID,
		access,
		params,
	)
}

func (s *mcpAuthorizationService) getMCPAuthorizationForProject(
	ctx context.Context,
	projectID string,
	authorizationID string,
) (*models.MCPAuthorization, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}
	if strings.TrimSpace(authorizationID) == "" {
		return nil, apperrors.InvalidRequest("MCP authorization ID is required.")
	}

	authorization, err := s.authorizationsStore.Get(ctx, authorizationID)
	if err != nil {
		return nil, err
	}
	if authorization.ProjectID != projectID {
		return nil, apperrors.NotFound("MCP authorization was not found.")
	}

	return authorization, nil
}

func (s *mcpAuthorizationService) validateHeaderReplacement(
	ctx context.Context,
	authorization *models.MCPAuthorization,
	connection *models.MCPConnection,
	headers map[string]string,
) error {
	if connection.Authentication.Type != models.MCPAuthenticationHeaders {
		return apperrors.InvalidRequest("Only header-based MCP authorizations support credential replacement.")
	}
	if err := s.validator.Validate(ctx, *authorization, headers); err != nil {
		return err
	}
	if authorization.CredentialSecretID == nil {
		return apperrors.InvalidRequest("MCP authorization has no credential secret.")
	}

	return nil
}

func (s *mcpAuthorizationService) verifyHeaderAuthorization(
	ctx context.Context,
	authorizationID string,
) (*models.MCPAuthorization, error) {
	snapshot, err := s.loadHeaderVerificationSnapshot(ctx, authorizationID)
	if err != nil {
		return nil, err
	}

	authorization := snapshot.Authorization
	discoveryInput := DiscoverMCPToolsInput{Headers: snapshot.Headers}
	_, discoveryErr := s.connections.DiscoverTools(
		ctx,
		authorization.ProjectID,
		authorization.ConnectionID,
		discoveryInput,
	)

	var discoveryFailure *apperrors.Error
	switch {
	case discoveryErr == nil:
		setVerificationSucceeded(authorization)
	case errors.As(discoveryErr, &discoveryFailure) && discoveryFailure.Code == apperrors.CodeMCPDiscoveryFailed:
		setVerificationFailed(authorization, discoveryFailure.Message)
	default:
		return nil, discoveryErr
	}

	if _, err := s.authorizationsStore.UpdateStatusForRevision(
		ctx,
		authorization.ID,
		authorization.Revision,
		authorization.Status,
	); err != nil {
		return nil, err
	}

	return s.authorizationsStore.Get(ctx, authorization.ID)
}

func (s *mcpAuthorizationService) verifyOAuthAuthorization(
	ctx context.Context,
	mcpAuth *models.MCPAuthorization,
) (*models.MCPAuthorization, error) {
	if !s.gatewayEnabled {
		return nil, apperrors.InvalidRequest("OAuth MCP authorization requires the gateway.")
	}
	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(mcpAuth.ProjectID),
		mcpAuth.ConnectionID,
		auth.MCPConnectionExecute,
	); err != nil {
		return nil, err
	}

	switch {
	case mcpAuth.Status.GatewayRegistrationID != "":
		return s.verifyConnectedOAuthAuthorization(ctx, mcpAuth)
	case mcpAuth.Status.OAuthFlow == nil:
		return nil, apperrors.InvalidRequest("Start the OAuth connect flow before verifying authorization.")
	default:
		return s.verifyOAuthConsent(ctx, mcpAuth)
	}
}

func (s *mcpAuthorizationService) verifyOAuthConsent(
	ctx context.Context,
	mcpAuth *models.MCPAuthorization,
) (*models.MCPAuthorization, error) {
	flow := mcpAuth.Status.OAuthFlow
	observation, err := s.oauthGateway.GetMCPOAuthStatus(ctx, flow.OAuthConfigID)
	if err != nil {
		return nil, err
	}

	switch observation.Status {
	case bifrost.MCPOAuthAuthorized:
		return s.completeOAuthAuthorization(ctx, mcpAuth)
	case bifrost.MCPOAuthPending:
		if !time.Now().Before(flow.ExpiresAt) {
			return s.recordOAuthNotReady(ctx, mcpAuth,
				models.MCPAuthorizationReasonConsentExpired,
				"The OAuth consent flow expired. Start a new connection.",
			)
		}
		return s.recordOAuthNotReady(ctx, mcpAuth,
			models.MCPAuthorizationReasonAwaitingConsent,
			"Waiting for the user to grant access.",
		)
	case bifrost.MCPOAuthFailed:
		return s.recordOAuthNotReady(ctx, mcpAuth,
			models.MCPAuthorizationReasonConsentFailed,
			"The OAuth consent flow failed. Start a new connection.",
		)
	default:
		return nil, apperrors.Internal(
			"Unable to determine OAuth authorization status.",
			fmt.Errorf("unexpected MCP OAuth status %q", observation.Status),
		)
	}
}

func (s *mcpAuthorizationService) completeOAuthAuthorization(
	ctx context.Context,
	mcpAuth *models.MCPAuthorization,
) (*models.MCPAuthorization, error) {
	flow := mcpAuth.Status.OAuthFlow
	if err := s.oauthGateway.CompleteMCPOAuth(ctx, flow.OAuthConfigID); err != nil {
		return nil, err
	}

	if err := s.oauthGateway.RefreshMCPRegistrationTools(ctx, flow.RegistrationID); err != nil {
		return nil, err
	}

	return s.updateOAuthVerificationStatus(ctx, mcpAuth, func(current *models.MCPAuthorization) {
		current.Status.GatewayRegistrationID = flow.RegistrationID
		current.Status.OAuthFlow = nil
		setVerificationSucceeded(current)
	})
}

func (s *mcpAuthorizationService) verifyConnectedOAuthAuthorization(
	ctx context.Context,
	mcpAuth *models.MCPAuthorization,
) (*models.MCPAuthorization, error) {
	err := s.oauthGateway.RefreshMCPRegistrationTools(ctx, mcpAuth.Status.GatewayRegistrationID)
	if err != nil {
		return nil, err
	}

	return s.updateOAuthVerificationStatus(ctx, mcpAuth, setVerificationSucceeded)
}

func (s *mcpAuthorizationService) recordOAuthNotReady(
	ctx context.Context,
	mcpAuth *models.MCPAuthorization,
	reason string,
	message string,
) (*models.MCPAuthorization, error) {
	return s.updateOAuthVerificationStatus(ctx, mcpAuth, func(current *models.MCPAuthorization) {
		meta.SetStatusCondition(&current.Status.Conditions, metav1.Condition{
			Type:               models.MCPAuthorizationReadyCondition,
			Status:             metav1.ConditionFalse,
			ObservedGeneration: current.Revision,
			Reason:             reason,
			Message:            message,
		})
	})
}

func (s *mcpAuthorizationService) updateOAuthVerificationStatus(
	ctx context.Context,
	expected *models.MCPAuthorization,
	update func(*models.MCPAuthorization),
) (*models.MCPAuthorization, error) {
	var current *models.MCPAuthorization
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		current, err = s.authorizationsStore.GetForUpdate(txCtx, expected.ID)
		if err != nil {
			return err
		}
		if err := checkMCPAuthorizationNotDeleting(current); err != nil {
			return err
		}

		if !sameOAuthVerificationTarget(current, expected) {
			return nil
		}

		update(current)
		_, err = s.authorizationsStore.UpdateStatusForRevision(txCtx, current.ID, current.Revision, current.Status)
		return err
	})
	if err != nil {
		return nil, err
	}
	return current, nil
}

func (s *mcpAuthorizationService) checkAuthorizationCredentialPermissions(
	ctx context.Context,
	authorization *models.MCPAuthorization,
) error {
	for _, permission := range []auth.Permission{auth.MCPAuthorizationWrite, auth.MCPAuthorizationExecute} {
		if err := s.permissions.Check(
			ctx,
			auth.ProjectScope(authorization.ProjectID),
			authorization.ID,
			permission,
		); err != nil {
			return err
		}
	}

	return s.permissions.Check(
		ctx,
		auth.ProjectScope(authorization.ProjectID),
		authorization.ConnectionID,
		auth.MCPConnectionExecute,
	)
}

func (s *mcpAuthorizationService) loadHeaderVerificationSnapshot(
	ctx context.Context,
	authorizationID string,
) (*headerVerificationSnapshot, error) {
	var authorization *models.MCPAuthorization
	var headers models.SecretData

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		authorization, err = s.authorizationsStore.GetForUpdate(txCtx, authorizationID)
		if err != nil {
			return err
		}

		if err := checkMCPAuthorizationNotDeleting(authorization); err != nil {
			return err
		}

		if err := s.permissions.Check(
			txCtx,
			auth.ProjectScope(authorization.ProjectID),
			authorization.ID,
			auth.MCPAuthorizationExecute,
		); err != nil {
			return err
		}
		if authorization.CredentialSecretID == nil {
			return apperrors.InvalidRequest("MCP authorization has no header credentials.")
		}

		organisationID, err := s.organisationResolver.OrganisationID(txCtx, authorization.ProjectID)
		if err != nil {
			return err
		}

		headers, err = s.secrets.ResolveInternalData(
			txCtx,
			&organisationID,
			*authorization.CredentialSecretID,
		)
		return err
	})
	if err != nil {
		return nil, err
	}

	return &headerVerificationSnapshot{
		Authorization: authorization,
		Headers:       headers,
	}, nil
}

func (s *mcpAuthorizationService) createHeaderSecret(
	ctx context.Context,
	authorization *models.MCPAuthorization,
	headers map[string]string,
) (*models.OrganisationSecret, error) {
	organisationID, err := s.organisationResolver.OrganisationID(
		ctx,
		authorization.ProjectID,
	)
	if err != nil {
		return nil, err
	}

	return s.secrets.CreateInternal(
		ctx,
		&organisationID,
		authorization.Name,
		models.SecretData(headers),
	)
}

func (s *mcpAuthorizationService) resolveOAuthClientConfiguration(
	ctx context.Context,
	connection *models.MCPConnection,
) (bifrost.MCPOAuthConfigurationRequest, error) {
	oauth := connection.Authentication.OAuth
	if oauth == nil {
		return bifrost.MCPOAuthConfigurationRequest{}, nil
	}

	configuration := bifrost.MCPOAuthConfigurationRequest{
		ClientID:         oauth.ClientID,
		AuthorizationURL: oauth.AuthorizationURL,
		TokenURL:         oauth.TokenURL,
		Scopes:           slices.Clone(oauth.Scopes),
	}
	if oauth.ClientSecretID == nil {
		return configuration, nil
	}

	clientSecret, err := s.secrets.ResolveInternal(
		ctx,
		&connection.OrgID,
		*oauth.ClientSecretID,
		models.MCPOAuthClientSecretKey,
	)
	if err != nil {
		return bifrost.MCPOAuthConfigurationRequest{}, err
	}

	configuration.ClientSecret = clientSecret
	return configuration, nil
}

func (s *mcpAuthorizationService) checkOAuthFlowCanBeReplaced(
	ctx context.Context,
	flow *models.MCPAuthorizationOAuthFlow,
) error {
	status, err := s.oauthGateway.GetMCPOAuthStatus(ctx, flow.OAuthConfigID)
	if bifrost.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	switch status.Status {
	case bifrost.MCPOAuthPending, bifrost.MCPOAuthFailed:
		return nil
	case bifrost.MCPOAuthAuthorized:
		return apperrors.MCPOAuthConsentAlreadyGranted()
	default:
		return apperrors.Internal(
			"Unable to determine whether the OAuth flow can be replaced.",
			fmt.Errorf("unexpected MCP OAuth status %q", status.Status),
		)
	}
}

func (s *mcpAuthorizationService) recordPendingOAuthFlow(
	ctx context.Context,
	expected *models.MCPAuthorization,
	flow *bifrost.MCPOAuthFlowResponse,
) (*models.MCPAuthorizationOAuthFlow, error) {
	pendingFlow := &models.MCPAuthorizationOAuthFlow{
		OAuthConfigID:    flow.OAuthConfigID,
		RegistrationID:   flow.RegistrationID,
		AuthorizationURL: flow.AuthorizationURL,
		ExpiresAt:        flow.ExpiresAt.UTC(),
	}

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		mcpAuth, err := s.authorizationsStore.GetForUpdate(txCtx, expected.ID)
		if err != nil {
			return err
		}

		if err := checkMCPAuthorizationNotDeleting(mcpAuth); err != nil {
			return err
		}

		if mcpAuth.Revision != expected.Revision {
			return apperrors.MCPAuthorizationChanged(mcpAuth.ID)
		}
		if mcpAuth.Status.GatewayRegistrationID != "" {
			return apperrors.MCPAuthorizationAlreadyConnected(mcpAuth.ID)
		}

		mcpAuth.Revision++
		mcpAuth.Status.OAuthFlow = pendingFlow

		meta.SetStatusCondition(
			&mcpAuth.Status.Conditions,
			metav1.Condition{
				Type:               models.MCPAuthorizationReadyCondition,
				Status:             metav1.ConditionFalse,
				ObservedGeneration: mcpAuth.Revision,
				Reason:             models.MCPAuthorizationReasonAwaitingConsent,
				Message:            "Waiting for the user to grant access.",
			},
		)

		return s.authorizationsStore.UpdateRevisionAndStatus(txCtx, mcpAuth)
	})
	if err != nil {
		return nil, err
	}

	return pendingFlow, nil
}

func oauthConnectResult(flow *models.MCPAuthorizationOAuthFlow) *MCPAuthorizationConnectResult {
	return &MCPAuthorizationConnectResult{
		AuthorizationURL: flow.AuthorizationURL,
		ExpiresAt:        flow.ExpiresAt.UTC(),
	}
}

func setVerificationPending(authorization *models.MCPAuthorization) {
	authorization.Status.LastVerifiedAt = nil

	meta.SetStatusCondition(
		&authorization.Status.Conditions,
		metav1.Condition{
			Type:               models.MCPAuthorizationReadyCondition,
			Status:             metav1.ConditionFalse,
			ObservedGeneration: authorization.Revision,
			Reason:             models.MCPAuthorizationReasonVerificationPending,
			Message:            "Credentials have not been verified against the MCP server.",
		},
	)
}

func setVerificationSucceeded(authorization *models.MCPAuthorization) {
	verifiedAt := time.Now().UTC()
	authorization.Status.LastVerifiedAt = &verifiedAt

	meta.SetStatusCondition(
		&authorization.Status.Conditions,
		metav1.Condition{
			Type:               models.MCPAuthorizationReadyCondition,
			ObservedGeneration: authorization.Revision,
			Status:             metav1.ConditionTrue,
			Reason:             models.MCPAuthorizationReasonDiscoverySucceeded,
			Message:            "Successfully connected to the MCP server and listed tools.",
		},
	)
}

func setVerificationFailed(authorization *models.MCPAuthorization, reason string) {
	meta.SetStatusCondition(
		&authorization.Status.Conditions,
		metav1.Condition{
			Type:               models.MCPAuthorizationReadyCondition,
			ObservedGeneration: authorization.Revision,
			Status:             metav1.ConditionFalse,
			Reason:             models.MCPAuthorizationReasonDiscoveryFailed,
			Message:            reason,
		},
	)
}

func sameOAuthVerificationTarget(current, expected *models.MCPAuthorization) bool {
	if current.Revision != expected.Revision {
		return false
	}
	if current.Status.GatewayRegistrationID != expected.Status.GatewayRegistrationID {
		return false
	}

	currentFlow := current.Status.OAuthFlow
	expectedFlow := expected.Status.OAuthFlow
	switch {
	case currentFlow == nil && expectedFlow == nil:
		return true
	case currentFlow == nil || expectedFlow == nil:
		return false
	default:
		return currentFlow.OAuthConfigID == expectedFlow.OAuthConfigID &&
			currentFlow.RegistrationID == expectedFlow.RegistrationID
	}
}

func checkMCPAuthorizationNotDeleting(mcpAuth *models.MCPAuthorization) error {
	if mcpAuth.DeletionTimestamp != nil {
		return apperrors.MCPAuthorizationDeleting(mcpAuth.ID)
	}
	return nil
}
