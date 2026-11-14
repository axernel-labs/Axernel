package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/gateway/bifrost"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"
)

const (
	maxConcurrentMCPConnectionResolutions = 5
	maxConcurrentMCPRegistrations         = 10
)

type MCPAccessService interface {
	InternalEnsureRunAccess(ctx context.Context, runID string) (*RunMCPAccess, error)
	InternalRevokeRunAccess(ctx context.Context, runID string) error
}

type MCPGateway interface {
	FindMCPRegistrationByName(
		ctx context.Context,
		name string,
	) (*bifrost.MCPRegistrationResponse, bool, error)

	CreateMCPRegistration(
		ctx context.Context,
		request bifrost.CreateMCPRegistrationRequest,
	) error

	FindVirtualKeyByName(
		ctx context.Context,
		name string,
	) (*bifrost.VirtualKeyResponse, bool, error)

	CreateMCPVirtualKey(
		ctx context.Context,
		request bifrost.CreateMCPVirtualKeyRequest,
	) (*bifrost.VirtualKeyResponse, error)

	DeleteVirtualKey(ctx context.Context, virtualKeyID string) error
	DeleteMCPRegistration(ctx context.Context, registrationID string) error
}

type MCPAccessServiceSpec struct {
	RunsStore                  stores.RunStore
	SessionsStore              stores.SessionStore
	AgentVersionsStore         stores.AgentVersionStore
	ConnectionsStore           stores.MCPConnectionStore
	AuthorizationsStore        stores.MCPAuthorizationStore
	SessionMCPCredentialsStore stores.SessionMCPCredentialsStore
	RunMCPCredentialsStore     stores.RunMCPCredentialsStore
	OrganisationResolver       auth.OrganisationResolver
	SecretService              SecretService
	Gateway                    MCPGateway
	GatewayEndpointURL         string
}

type RunMCPAccess struct {
	EndpointURL string
	Credential  MCPAccessCredential
}

type MCPAccessCredential struct {
	HeaderName  string
	ValuePrefix string
	Value       string
}

type mcpAccessService struct {
	runsStore                  stores.RunStore
	sessionsStore              stores.SessionStore
	agentVersionsStore         stores.AgentVersionStore
	connectionsStore           stores.MCPConnectionStore
	authorizationsStore        stores.MCPAuthorizationStore
	sessionMCPCredentialsStore stores.SessionMCPCredentialsStore
	runMCPCredentialsStore     stores.RunMCPCredentialsStore
	organisationResolver       auth.OrganisationResolver
	secrets                    SecretService
	gateway                    MCPGateway
	gatewayEndpointURL         string
}

type resolvedRunMCPConnection struct {
	Connection   *models.MCPConnection
	AllowedTools []string
	Headers      map[string]string
}

type mcpCredentialReference struct {
	AuthorizationID *string
	HeadersSecretID *string
}

func NewMCPAccessService(spec MCPAccessServiceSpec) MCPAccessService {
	return &mcpAccessService{
		runsStore:                  spec.RunsStore,
		sessionsStore:              spec.SessionsStore,
		agentVersionsStore:         spec.AgentVersionsStore,
		connectionsStore:           spec.ConnectionsStore,
		authorizationsStore:        spec.AuthorizationsStore,
		sessionMCPCredentialsStore: spec.SessionMCPCredentialsStore,
		runMCPCredentialsStore:     spec.RunMCPCredentialsStore,
		organisationResolver:       spec.OrganisationResolver,
		secrets:                    spec.SecretService,
		gateway:                    spec.Gateway,
		gatewayEndpointURL:         spec.GatewayEndpointURL,
	}
}

func (s *mcpAccessService) InternalEnsureRunAccess(
	ctx context.Context,
	runID string,
) (*RunMCPAccess, error) {
	connections, err := s.resolveRunMCPConnections(ctx, runID)
	if err != nil {
		return nil, err
	}
	if len(connections) == 0 {
		return nil, nil
	}

	grants, err := s.ensureRunMCPRegistrations(ctx, runID, connections)
	if err != nil {
		return nil, err
	}

	key, err := s.ensureRunMCPVirtualKey(ctx, runID, grants)
	if err != nil {
		return nil, err
	}

	return &RunMCPAccess{
		EndpointURL: s.gatewayEndpointURL,
		Credential: MCPAccessCredential{
			HeaderName: bifrost.VirtualKeyHeader,
			Value:      key.Value,
		},
	}, nil
}

func (s *mcpAccessService) InternalRevokeRunAccess(
	ctx context.Context,
	runID string,
) error {
	if err := s.deleteRunMCPVirtualKey(ctx, runID); err != nil {
		return err
	}

	run, err := s.runsStore.Get(ctx, runID)
	if err != nil {
		return err
	}
	session, err := s.sessionsStore.Get(ctx, run.SessionID)
	if err != nil {
		return err
	}
	version, err := s.agentVersionsStore.Get(ctx, session.AgentVersionID)
	if err != nil {
		return err
	}

	group, cleanupCtx := errgroup.WithContext(ctx)
	group.SetLimit(maxConcurrentMCPRegistrations)
	for _, connection := range version.Spec.MCPConnections {
		group.Go(func() error {
			return s.deleteRunMCPRegistration(cleanupCtx, runID, connection.ConnectionID)
		})
	}

	return group.Wait()
}

func (s *mcpAccessService) deleteRunMCPVirtualKey(ctx context.Context, runID string) error {
	key, found, err := s.gateway.FindVirtualKeyByName(ctx, runMCPVirtualKeyName(runID))
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	err = s.gateway.DeleteVirtualKey(ctx, key.ID)
	if bifrost.IsNotFound(err) {
		return nil
	}

	return err
}

func (s *mcpAccessService) deleteRunMCPRegistration(
	ctx context.Context,
	runID string,
	connectionID string,
) error {
	registration, found, err := s.gateway.FindMCPRegistrationByName(
		ctx,
		runMCPRegistrationName(runID, connectionID),
	)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	err = s.gateway.DeleteMCPRegistration(ctx, registration.Config.ID)
	if bifrost.IsNotFound(err) {
		return nil
	}

	return err
}

func (s *mcpAccessService) ensureRunMCPRegistrations(
	ctx context.Context,
	runID string,
	connections []resolvedRunMCPConnection,
) ([]bifrost.VirtualKeyMCPRequest, error) {
	grants := make([]bifrost.VirtualKeyMCPRequest, len(connections))
	group, registrationCtx := errgroup.WithContext(ctx)
	group.SetLimit(maxConcurrentMCPRegistrations)

	for index, connection := range connections {
		group.Go(func() error {
			registration, err := s.ensureRunMCPRegistration(registrationCtx, runID, connection)
			if err != nil {
				return err
			}

			grants[index] = bifrost.VirtualKeyMCPRequest{
				RegistrationName: registration.Config.Name,
				AllowedTools:     connection.AllowedTools,
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}

	return grants, nil
}

func (s *mcpAccessService) ensureRunMCPVirtualKey(
	ctx context.Context,
	runID string,
	grants []bifrost.VirtualKeyMCPRequest,
) (*bifrost.VirtualKeyResponse, error) {
	request := bifrost.CreateMCPVirtualKeyRequest{
		VirtualKeyName: runMCPVirtualKeyName(runID),
		MCPConfigs:     grants,
	}

	key, found, err := s.gateway.FindVirtualKeyByName(ctx, request.VirtualKeyName)
	if err != nil {
		return nil, err
	}

	if !found {
		var createErr error
		key, createErr = s.gateway.CreateMCPVirtualKey(ctx, request)
		switch {
		case createErr == nil:
			return key, nil

		case bifrost.IsAlreadyExists(createErr):
			key, found, err = s.gateway.FindVirtualKeyByName(ctx, request.VirtualKeyName)
			if err != nil {
				return nil, err
			}
			if !found {
				return nil, createErr
			}

		default:
			return nil, createErr
		}
	}

	if err := verifyRunMCPVirtualKey(key, request); err != nil {
		return nil, err
	}

	return key, nil
}

func (s *mcpAccessService) ensureRunMCPRegistration(
	ctx context.Context,
	runID string,
	connection resolvedRunMCPConnection,
) (*bifrost.MCPRegistrationResponse, error) {
	name := runMCPRegistrationName(runID, connection.Connection.ID)
	registration, found, err := s.gateway.FindMCPRegistrationByName(ctx, name)
	if err != nil {
		return nil, err
	}

	if !found {
		request, err := buildMCPRegistrationRequest(name, connection)
		if err != nil {
			return nil, err
		}

		err = s.gateway.CreateMCPRegistration(ctx, request)
		if err != nil && !bifrost.IsAlreadyExists(err) {
			return nil, err
		}

		registration, found, err = s.gateway.FindMCPRegistrationByName(ctx, name)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, apperrors.MCPRegistrationNotReady(name, "not_found")
		}
	}

	if err := checkMCPRegistrationReadiness(registration); err != nil {
		return nil, err
	}

	return registration, nil
}

func (s *mcpAccessService) resolveRunMCPConnections(
	ctx context.Context,
	runID string,
) ([]resolvedRunMCPConnection, error) {
	run, err := s.runsStore.Get(ctx, runID)
	if err != nil {
		return nil, err
	}

	session, err := s.sessionsStore.Get(ctx, run.SessionID)
	if err != nil {
		return nil, err
	}

	version, err := s.agentVersionsStore.Get(ctx, session.AgentVersionID)
	if err != nil {
		return nil, err
	}
	if len(version.Spec.MCPConnections) == 0 {
		return nil, nil
	}

	organisationID, err := s.organisationResolver.OrganisationID(ctx, session.ProjectID)
	if err != nil {
		return nil, err
	}

	credentials, err := s.loadEffectiveMCPCredentials(ctx, run.ID, session.ID)
	if err != nil {
		return nil, err
	}

	connections := make([]resolvedRunMCPConnection, len(version.Spec.MCPConnections))
	group, resolveCtx := errgroup.WithContext(ctx)
	group.SetLimit(maxConcurrentMCPConnectionResolutions)

	for index, declaredConnection := range version.Spec.MCPConnections {
		group.Go(func() error {
			connection, err := s.resolveDeclaredMCPConnection(
				resolveCtx,
				session.ProjectID,
				organisationID,
				declaredConnection,
				credentials,
			)
			if err != nil {
				return err
			}

			connections[index] = connection
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}

	return connections, nil
}

func (s *mcpAccessService) resolveDeclaredMCPConnection(
	ctx context.Context,
	projectID string,
	organisationID string,
	declaredConnection models.AgentMCPConnection,
	credentials map[string]mcpCredentialReference,
) (resolvedRunMCPConnection, error) {
	connection, err := s.connectionsStore.Get(ctx, declaredConnection.ConnectionID)
	if err != nil {
		return resolvedRunMCPConnection{}, err
	}
	if connection.OrgID != organisationID {
		return resolvedRunMCPConnection{}, apperrors.MCPAccessInvalid(
			"MCP connection does not belong to the session's organisation.",
		)
	}

	headers, err := s.resolveConnectionHeaders(ctx, projectID, connection, credentials)
	if err != nil {
		return resolvedRunMCPConnection{}, err
	}

	return resolvedRunMCPConnection{
		Connection:   connection,
		AllowedTools: declaredConnection.AllowedTools,
		Headers:      headers,
	}, nil
}

func (s *mcpAccessService) loadEffectiveMCPCredentials(
	ctx context.Context,
	runID string,
	sessionID string,
) (map[string]mcpCredentialReference, error) {
	var sessionDefaults []models.SessionMCPCredentials
	var runOverrides []models.RunMCPCredentials

	group, queryCtx := errgroup.WithContext(ctx)
	group.Go(func() error {
		var err error
		sessionDefaults, err = s.sessionMCPCredentialsStore.ListForSession(queryCtx, sessionID)
		return err
	})
	group.Go(func() error {
		var err error
		runOverrides, err = s.runMCPCredentialsStore.ListForRun(queryCtx, runID)
		return err
	})

	if err := group.Wait(); err != nil {
		return nil, err
	}

	credentialsByConnectionID := make(map[string]mcpCredentialReference)
	for _, credentials := range sessionDefaults {
		credentialsByConnectionID[credentials.ConnectionID] = mcpCredentialReference{
			AuthorizationID: credentials.AuthorizationID,
			HeadersSecretID: credentials.HeadersSecretID,
		}
	}

	for _, credentials := range runOverrides {
		credentialsByConnectionID[credentials.ConnectionID] = mcpCredentialReference{
			AuthorizationID: credentials.AuthorizationID,
			HeadersSecretID: credentials.HeadersSecretID,
		}
	}

	return credentialsByConnectionID, nil
}

func (s *mcpAccessService) resolveConnectionHeaders(
	ctx context.Context,
	projectID string,
	connection *models.MCPConnection,
	credentialsByConnectionID map[string]mcpCredentialReference,
) (map[string]string, error) {
	switch connection.Authentication.Type {
	case models.MCPAuthenticationNone:
		return nil, nil

	case models.MCPAuthenticationHeaders:
		credentials, found := credentialsByConnectionID[connection.ID]
		if !found {
			return nil, apperrors.MCPAccessInvalid(
				fmt.Sprintf("MCP credentials are missing for connection %q.", connection.Name),
			)
		}

		return s.resolveHeaderCredentials(ctx, projectID, connection, credentials)

	case models.MCPAuthenticationOAuth:
		return nil, apperrors.MCPAccessInvalid("OAuth MCP access is not implemented yet.")

	default:
		return nil, apperrors.MCPAccessInvalid("Unsupported MCP authentication type.")
	}
}

func (s *mcpAccessService) resolveHeaderCredentials(
	ctx context.Context,
	projectID string,
	connection *models.MCPConnection,
	credentials mcpCredentialReference,
) (map[string]string, error) {
	switch {
	case credentials.HeadersSecretID != nil:
		return s.secrets.ResolveInternalData(ctx, &connection.OrgID, *credentials.HeadersSecretID)

	case credentials.AuthorizationID != nil:
		return s.resolveAuthorizationHeaders(ctx, projectID, connection, *credentials.AuthorizationID)

	default:
		return nil, apperrors.MCPAccessInvalid(
			"MCP credentials have no header secret or authorization reference.",
		)
	}
}

func (s *mcpAccessService) resolveAuthorizationHeaders(
	ctx context.Context,
	projectID string,
	connection *models.MCPConnection,
	authorizationID string,
) (map[string]string, error) {
	authorization, err := s.authorizationsStore.Get(ctx, authorizationID)
	if err != nil {
		return nil, err
	}

	if authorization.ProjectID != projectID {
		return nil, apperrors.MCPAccessInvalid(
			"MCP authorization does not belong to the session's project.",
		)
	}
	if authorization.ConnectionID != connection.ID {
		return nil, apperrors.MCPAccessInvalid("MCP authorization belongs to a different connection.")
	}
	if authorization.CredentialSecretID == nil {
		return nil, apperrors.MCPAccessInvalid("MCP authorization has no header credentials.")
	}

	return s.secrets.ResolveInternalData(ctx, &connection.OrgID, *authorization.CredentialSecretID)
}

func buildMCPRegistrationRequest(
	name string,
	connection resolvedRunMCPConnection,
) (bifrost.CreateMCPRegistrationRequest, error) {
	var authentication bifrost.MCPAuthenticationType

	switch connection.Connection.Authentication.Type {
	case models.MCPAuthenticationNone:
		authentication = bifrost.MCPAuthenticationNone

	case models.MCPAuthenticationHeaders:
		authentication = bifrost.MCPAuthenticationHeaders

	default:
		return bifrost.CreateMCPRegistrationRequest{}, apperrors.MCPAccessInvalid(
			"Unsupported authentication type for private MCP registration.",
		)
	}

	return bifrost.CreateMCPRegistrationRequest{
		Name:           name,
		ConnectionType: bifrost.MCPConnectionHTTP,
		EndpointURL:    connection.Connection.EndpointURL,
		Authentication: authentication,
		Headers:        connection.Headers,
		AllowedTools:   connection.AllowedTools,
		AllowByDefault: false,
	}, nil
}

func checkMCPRegistrationReadiness(registration *bifrost.MCPRegistrationResponse) error {
	switch registration.State {
	case bifrost.MCPRegistrationHealthy:
		return nil

	case bifrost.MCPRegistrationDisabled:
		return apperrors.MCPAccessInvalid(
			fmt.Sprintf("MCP registration %q is disabled.", registration.Config.Name),
		)

	default:
		return apperrors.MCPRegistrationNotReady(registration.Config.Name, string(registration.State))
	}
}

func runMCPRegistrationName(runID string, connectionID string) string {
	digest := sha256.Sum256([]byte(runID + ":" + connectionID))
	return "axernel_mcp_" + hex.EncodeToString(digest[:12])
}

func verifyRunMCPVirtualKey(
	key *bifrost.VirtualKeyResponse,
	expected bifrost.CreateMCPVirtualKeyRequest,
) error {
	switch {
	case key.VirtualKeyName != expected.VirtualKeyName:
		return runMCPVirtualKeyMismatch(expected.VirtualKeyName, "name")

	case !key.IsActive:
		return runMCPVirtualKeyMismatch(expected.VirtualKeyName, "active state")

	case key.Value == "":
		return runMCPVirtualKeyMismatch(expected.VirtualKeyName, "credential")

	case key.AllowAllProviders || len(key.ProviderConfigs) != 0:
		return runMCPVirtualKeyMismatch(expected.VirtualKeyName, "provider access")
	}

	return verifyMCPVirtualKeyGrants(expected.VirtualKeyName, key.MCPConfigs, expected.MCPConfigs)
}

func verifyMCPVirtualKeyGrants(
	keyName string,
	actual []bifrost.VirtualKeyMCPResponse,
	expected []bifrost.VirtualKeyMCPRequest,
) error {
	actualByRegistration := lo.KeyBy(
		actual,
		func(grant bifrost.VirtualKeyMCPResponse) string {
			return grant.Registration.Name
		},
	)

	switch {
	case len(actualByRegistration) != len(actual):
		return runMCPVirtualKeyMismatch(keyName, "duplicate MCP registrations")

	case len(actual) != len(expected):
		return runMCPVirtualKeyMismatch(keyName, "MCP registrations")
	}

	for _, expectedGrant := range expected {
		actualGrant, found := actualByRegistration[expectedGrant.RegistrationName]
		if !found {
			return runMCPVirtualKeyMismatch(
				keyName,
				fmt.Sprintf("registration %q", expectedGrant.RegistrationName),
			)
		}
		if !sameMCPAllowedTools(actualGrant.AllowedTools, expectedGrant.AllowedTools) {
			return runMCPVirtualKeyMismatch(
				keyName,
				fmt.Sprintf("allowed tools for registration %q", expectedGrant.RegistrationName),
			)
		}
	}

	return nil
}

func sameMCPAllowedTools(actual []string, expected []string) bool {
	actualTools := slices.Clone(actual)
	expectedTools := slices.Clone(expected)
	slices.Sort(actualTools)
	slices.Sort(expectedTools)
	return slices.Equal(actualTools, expectedTools)
}

func runMCPVirtualKeyName(runID string) string {
	return "axernel-mcp-run-" + runID
}

func runMCPVirtualKeyMismatch(name string, field string) error {
	return apperrors.MCPAccessInvalid(
		fmt.Sprintf("Run MCP virtual key %q has an unexpected %s.", name, field),
	)
}
