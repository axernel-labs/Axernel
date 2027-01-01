package services

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/axernel-labs/axernel/internal/auth"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/internal/validator"
)

type AgentMCPConnectionInput = validator.AgentMCPConnectionInput

type AgentSkillBundleInput = validator.AgentSkillBundleInput

type AgentVersionInput struct {
	ConfiguredModelID    string
	EnvironmentVersionID string
	SkillBundles         []AgentSkillBundleInput
	MCPConnections       []AgentMCPConnectionInput
	EnvironmentSecrets   []EnvironmentSecretInput
	Spec                 models.AgentSpec
}

type CreateAgentInput struct {
	Name        string
	Description string
	Version     AgentVersionInput
}

type UpdateAgentInput struct {
	BaseVersion int
	Name        string
	Description string
	Version     AgentVersionInput
}

type AgentService interface {
	CreateForProject(ctx context.Context, projectID string, input CreateAgentInput) (*models.Agent, error)
	ListForProject(
		ctx context.Context,
		projectID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.Agent], error)
	GetForProject(ctx context.Context, projectID, agentID string) (*models.Agent, error)
	UpdateForProject(
		ctx context.Context,
		projectID string,
		agentID string,
		input UpdateAgentInput,
	) (*models.Agent, error)
	ListVersions(
		ctx context.Context,
		projectID string,
		agentID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.AgentVersion], error)
	GetVersion(ctx context.Context, projectID, agentID, versionID string) (*models.AgentVersion, error)
}

type AgentServiceSpec struct {
	SkillBundlesStore        stores.SkillBundleStore
	SkillBundleVersionsStore stores.SkillBundleVersionStore
	MCPConnectionsStore      stores.MCPConnectionStore
	AgentValidator           validator.AgentValidator
	PermissionService        auth.PermissionService
	OrganisationResolver     auth.OrganisationResolver
	AgentStore               stores.AgentStore
	AgentVersionStore        stores.AgentVersionStore
	ConfiguredModelStore     stores.ConfiguredModelStore
	EnvironmentVersionStore  stores.EnvironmentVersionStore
	SecretService            SecretService
	AtomicExecutor           stores.AtomicExecutor
}

type agentService struct {
	skillBundlesStore        stores.SkillBundleStore
	skillBundleVersionsStore stores.SkillBundleVersionStore
	mcpConnectionsStore      stores.MCPConnectionStore
	validator                validator.AgentValidator
	permissions              auth.PermissionService
	organisationResolver     auth.OrganisationResolver
	agentsStore              stores.AgentStore
	versionsStore            stores.AgentVersionStore
	modelsStore              stores.ConfiguredModelStore
	environmentVersionsStore stores.EnvironmentVersionStore
	secrets                  SecretService
	atomicExecutor           stores.AtomicExecutor
}

func NewAgentService(spec AgentServiceSpec) AgentService {
	return &agentService{
		skillBundlesStore:        spec.SkillBundlesStore,
		skillBundleVersionsStore: spec.SkillBundleVersionsStore,
		mcpConnectionsStore:      spec.MCPConnectionsStore,
		validator:                spec.AgentValidator,
		permissions:              spec.PermissionService,
		organisationResolver:     spec.OrganisationResolver,
		agentsStore:              spec.AgentStore,
		versionsStore:            spec.AgentVersionStore,
		modelsStore:              spec.ConfiguredModelStore,
		environmentVersionsStore: spec.EnvironmentVersionStore,
		secrets:                  spec.SecretService,
		atomicExecutor:           spec.AtomicExecutor,
	}
}

func (s *agentService) CreateForProject(
	ctx context.Context,
	projectID string,
	input CreateAgentInput,
) (*models.Agent, error) {
	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		"",
		auth.AgentCreate,
	); err != nil {
		return nil, err
	}

	if err := validateAgentName(input.Name); err != nil {
		return nil, err
	}

	if input.Version.Spec.Harness == "" {
		input.Version.Spec.Harness = models.AgentHarnessPi
	}

	version, err := s.resolveAgentVersion(ctx, projectID, input.Version)
	if err != nil {
		return nil, err
	}

	return s.createAgentWithVersion(ctx, projectID, input.Name, input.Description, version)
}

func (s *agentService) ListForProject(
	ctx context.Context,
	projectID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.Agent], error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}

	access, err := s.permissions.ListAccess(ctx, auth.ProjectScope(projectID), auth.ResourceAgents)
	if err != nil {
		return nil, err
	}

	return s.agentsStore.List(ctx, projectID, access, params)
}

func (s *agentService) GetForProject(
	ctx context.Context,
	projectID, agentID string,
) (*models.Agent, error) {
	agent, err := s.agentsStore.Get(ctx, agentID)
	if err != nil {
		return nil, apperrors.WithNotFoundMessage(err, "Agent not found.")
	}

	if agent.ProjectID != projectID {
		return nil, apperrors.NotFound("Agent not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		agent.ID,
		auth.AgentRead,
	); err != nil {
		return nil, err
	}

	return agent, nil
}

func (s *agentService) UpdateForProject(
	ctx context.Context,
	projectID string,
	agentID string,
	input UpdateAgentInput,
) (*models.Agent, error) {
	if err := validateAgentName(input.Name); err != nil {
		return nil, err
	}

	var agent *models.Agent
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.agentsStore.GetForUpdate(txCtx, agentID)
		if err != nil {
			return apperrors.WithNotFoundMessage(err, "Agent not found.")
		}

		if current.ProjectID != projectID {
			return apperrors.NotFound("Agent not found.")
		}

		if err := s.permissions.Check(
			txCtx,
			auth.ProjectScope(projectID),
			current.ID,
			auth.AgentWrite,
		); err != nil {
			return err
		}

		if current.CurrentVersion.Version != input.BaseVersion {
			return apperrors.Conflict("agent", current.ID)
		}

		if input.Version.Spec.Harness == "" {
			input.Version.Spec.Harness = current.CurrentVersion.Spec.Harness
		}

		if input.Version.Spec.BuiltinTools == nil {
			input.Version.Spec.BuiltinTools = current.CurrentVersion.Spec.BuiltinTools
		}

		version, err := s.resolveAgentVersion(txCtx, projectID, input.Version)
		if err != nil {
			return err
		}

		if err := s.agentsStore.UpdateNameAndDescription(
			txCtx, current.ID, input.Name, input.Description,
		); err != nil {
			return err
		}

		unchanged, err := agentVersionMatches(*current.CurrentVersion, version)
		if err != nil {
			return err
		}
		if unchanged {
			agent, err = s.agentsStore.Get(txCtx, current.ID)
			return err
		}

		agent, err = s.publishAgentVersion(txCtx, current, version)
		return err
	})
	if err != nil {
		return nil, err
	}

	return agent, nil
}

func (s *agentService) ListVersions(
	ctx context.Context,
	projectID string,
	agentID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.AgentVersion], error) {
	agent, err := s.GetForProject(ctx, projectID, agentID)
	if err != nil {
		return nil, err
	}

	return s.versionsStore.ListForAgent(ctx, agent.ID, params)
}

func (s *agentService) GetVersion(
	ctx context.Context,
	projectID string,
	agentID string,
	versionID string,
) (*models.AgentVersion, error) {
	agent, err := s.GetForProject(ctx, projectID, agentID)
	if err != nil {
		return nil, err
	}

	version, err := s.versionsStore.Get(ctx, versionID)
	if err != nil {
		return nil, apperrors.WithNotFoundMessage(err, "Agent version not found.")
	}

	if version.AgentID != agent.ID {
		return nil, apperrors.NotFound("Agent version not found.")
	}

	return version, nil
}

func (s *agentService) resolveAgentVersion(
	ctx context.Context,
	projectID string,
	input AgentVersionInput,
) (models.AgentVersion, error) {
	if err := validateAgentVersionReferences(input); err != nil {
		return models.AgentVersion{}, err
	}
	if err := s.validator.ValidateSpec(ctx, input.Spec); err != nil {
		return models.AgentVersion{}, err
	}
	if err := s.validator.ValidateMCPConnections(input.MCPConnections); err != nil {
		return models.AgentVersion{}, err
	}
	if err := s.validator.ValidateSkillBundles(input.SkillBundles); err != nil {
		return models.AgentVersion{}, err
	}

	organisationID, err := s.organisationResolver.OrganisationID(ctx, projectID)
	if err != nil {
		return models.AgentVersion{}, err
	}

	model, err := s.modelsStore.GetAvailableForOrganisation(ctx, organisationID, input.ConfiguredModelID)
	if err != nil {
		return models.AgentVersion{}, apperrors.WithNotFoundMessage(
			err, fmt.Sprintf("Configured model %q not found.", input.ConfiguredModelID),
		)
	}
	if err := s.validator.ValidateModelSettings(input.Spec.ModelSettings, *model); err != nil {
		return models.AgentVersion{}, err
	}

	environment, err := s.environmentVersionsStore.GetAvailableForProject(ctx, projectID, input.EnvironmentVersionID)
	if err != nil {
		return models.AgentVersion{}, apperrors.WithNotFoundMessage(
			err, fmt.Sprintf("Environment version %q not found.", input.EnvironmentVersionID),
		)
	}
	if err := s.validator.ValidateEnvironmentSecrets(input.EnvironmentSecrets, environment.Spec.Variables); err != nil {
		return models.AgentVersion{}, err
	}

	spec := input.Spec
	spec.MCPConnections, err = s.resolveMCPConnections(ctx, organisationID, input.MCPConnections)
	if err != nil {
		return models.AgentVersion{}, err
	}
	spec.SkillBundles, err = s.resolveSkillBundles(ctx, organisationID, input.SkillBundles)
	if err != nil {
		return models.AgentVersion{}, err
	}
	spec.EnvironmentSecrets, err = s.secrets.PinEnvironmentSecretsForProject(ctx, projectID, input.EnvironmentSecrets)
	if err != nil {
		return models.AgentVersion{}, err
	}

	return models.AgentVersion{
		ConfiguredModelID:    input.ConfiguredModelID,
		EnvironmentVersionID: input.EnvironmentVersionID,
		Spec:                 spec,
	}, nil
}

func (s *agentService) createAgentWithVersion(
	ctx context.Context,
	projectID string,
	name string,
	description string,
	version models.AgentVersion,
) (*models.Agent, error) {
	var agent *models.Agent

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		created, err := s.agentsStore.Create(txCtx, &models.Agent{
			ProjectID:   projectID,
			Name:        name,
			Description: description,
		})
		if err != nil {
			return err
		}

		version.AgentID = created.ID
		version.Version = 1
		saved, err := s.versionsStore.Create(txCtx, &version)
		if err != nil {
			return err
		}

		if err := s.agentsStore.SetCurrentVersion(txCtx, created.ID, saved.ID); err != nil {
			return err
		}

		agent, err = s.agentsStore.Get(txCtx, created.ID)
		return err
	})
	if err != nil {
		return nil, err
	}

	return agent, nil
}

func (s *agentService) publishAgentVersion(
	ctx context.Context,
	agent *models.Agent,
	version models.AgentVersion,
) (*models.Agent, error) {
	version.AgentID = agent.ID
	version.Version = agent.CurrentVersion.Version + 1
	saved, err := s.versionsStore.Create(ctx, &version)
	if err != nil {
		return nil, err
	}

	if err := s.agentsStore.SetCurrentVersion(ctx, agent.ID, saved.ID); err != nil {
		return nil, err
	}

	return s.agentsStore.Get(ctx, agent.ID)
}

func agentVersionMatches(current, next models.AgentVersion) (bool, error) {
	if current.ConfiguredModelID != next.ConfiguredModelID ||
		current.EnvironmentVersionID != next.EnvironmentVersionID {
		return false, nil
	}

	currentSpec, err := normalizedAgentSpec(current.Spec)
	if err != nil {
		return false, err
	}
	nextSpec, err := normalizedAgentSpec(next.Spec)
	if err != nil {
		return false, err
	}

	return reflect.DeepEqual(currentSpec, nextSpec), nil
}

func normalizedAgentSpec(spec models.AgentSpec) (any, error) {
	encoded, err := json.Marshal(spec)
	if err != nil {
		return nil, fmt.Errorf("encode agent spec: %w", err)
	}

	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		return nil, fmt.Errorf("decode agent spec: %w", err)
	}
	return decoded, nil
}

func (s *agentService) resolveMCPConnections(
	ctx context.Context,
	organisationID string,
	selections []AgentMCPConnectionInput,
) ([]models.AgentMCPConnection, error) {
	connections := make([]models.AgentMCPConnection, 0, len(selections))
	for _, selection := range selections {
		connection, err := s.mcpConnectionsStore.GetByName(ctx, organisationID, selection.ConnectionName)
		if err != nil {
			return nil, apperrors.WithNotFoundMessage(
				err, fmt.Sprintf("MCP connection %q not found.", selection.ConnectionName),
			)
		}

		connections = append(connections, models.AgentMCPConnection{
			ConnectionID:   connection.ID,
			ConnectionName: connection.Name,
			AllowedTools:   slices.Clone(selection.AllowedTools),
		})
	}

	return connections, nil
}

func (s *agentService) resolveSkillBundles(
	ctx context.Context,
	organisationID string,
	selections []AgentSkillBundleInput,
) ([]models.AgentSkillBundle, error) {
	bundles := make([]models.AgentSkillBundle, 0, len(selections))

	for _, selection := range selections {
		bundle, err := s.skillBundlesStore.GetByName(ctx, organisationID, selection.Name)
		if err != nil {
			return nil, apperrors.WithNotFoundMessage(
				err, fmt.Sprintf("Skill bundle %q not found.", selection.Name),
			)
		}

		version, err := s.resolveSkillBundleVersion(ctx, bundle, selection.Version)
		if err != nil {
			return nil, err
		}

		bundles = append(bundles, models.AgentSkillBundle{
			BundleName:      bundle.Name,
			BundleVersionID: version.ID,
			Version:         int32(version.Version),
		})
	}

	return bundles, nil
}

func (s *agentService) resolveSkillBundleVersion(
	ctx context.Context,
	bundle *models.SkillBundle,
	requestedVersion *int32,
) (*models.SkillBundleVersion, error) {
	if requestedVersion != nil {
		version, err := s.skillBundleVersionsStore.GetByVersion(ctx, bundle.ID, int(*requestedVersion))
		if err != nil {
			return nil, apperrors.WithNotFoundMessage(
				err, fmt.Sprintf("Skill bundle %q has no version %d.", bundle.Name, *requestedVersion),
			)
		}
		return version, nil
	}

	if bundle.CurrentVersion == nil {
		return nil, fmt.Errorf("skill bundle %s has no loaded current version", bundle.ID)
	}

	return bundle.CurrentVersion, nil
}

func validateAgentName(name string) error {
	if strings.TrimSpace(name) == "" {
		return apperrors.InvalidRequest("Agent name is required.")
	}
	return nil
}

func validateAgentVersionReferences(input AgentVersionInput) error {
	switch {
	case strings.TrimSpace(input.ConfiguredModelID) == "":
		return apperrors.InvalidRequest("Configured model ID is required.")
	case strings.TrimSpace(input.EnvironmentVersionID) == "":
		return apperrors.InvalidRequest("Environment version ID is required.")
	default:
		return nil
	}
}
