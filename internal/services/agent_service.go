package services

import (
	"context"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

type CreateAgentInput struct {
	Name                 string
	Description          string
	ConfiguredModelID    string
	EnvironmentVersionID string
	Spec                 models.AgentSpec
}

type AgentService interface {
	CreateForProject(ctx context.Context, projectID string, input CreateAgentInput) (*models.Agent, error)
	GetForProject(ctx context.Context, projectID, agentID string) (*models.Agent, error)
}

type AgentServiceSpec struct {
	AgentValidator          validator.AgentValidator
	PermissionService       auth.PermissionService
	OrganisationResolver    auth.OrganisationResolver
	AgentStore              stores.AgentStore
	AgentVersionStore       stores.AgentVersionStore
	ConfiguredModelStore    stores.ConfiguredModelStore
	EnvironmentVersionStore stores.EnvironmentVersionStore
	AtomicExecutor          stores.AtomicExecutor
}

type agentService struct {
	validator                validator.AgentValidator
	permissions              auth.PermissionService
	organisationResolver     auth.OrganisationResolver
	agentsStore              stores.AgentStore
	versionsStore            stores.AgentVersionStore
	modelsStore              stores.ConfiguredModelStore
	environmentVersionsStore stores.EnvironmentVersionStore
	atomicExecutor           stores.AtomicExecutor
}

func NewAgentService(spec AgentServiceSpec) AgentService {
	return &agentService{
		validator:                spec.AgentValidator,
		permissions:              spec.PermissionService,
		organisationResolver:     spec.OrganisationResolver,
		agentsStore:              spec.AgentStore,
		versionsStore:            spec.AgentVersionStore,
		modelsStore:              spec.ConfiguredModelStore,
		environmentVersionsStore: spec.EnvironmentVersionStore,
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
		auth.ResourceAgents,
		"",
		auth.ActionCreate,
	); err != nil {
		return nil, err
	}

	if err := validateAgentInput(input); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateSpec(ctx, input.Spec); err != nil {
		return nil, err
	}

	organisationID, err := s.organisationResolver.OrganisationID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	model, err := s.modelsStore.GetAvailableForOrganisation(ctx, organisationID, input.ConfiguredModelID)
	if err != nil {
		return nil, err
	}
	if err := s.validator.ValidateModelSettings(input.Spec.ModelSettings, *model); err != nil {
		return nil, err
	}

	if _, err := s.environmentVersionsStore.GetAvailableForProject(ctx, projectID, input.EnvironmentVersionID); err != nil {
		return nil, err
	}

	return s.createAgentWithVersion(ctx, projectID, input)
}

func (s *agentService) GetForProject(
	ctx context.Context,
	projectID, agentID string,
) (*models.Agent, error) {
	agent, err := s.agentsStore.Get(ctx, agentID)
	if err != nil {
		return nil, err
	}

	if agent.ProjectID != projectID {
		return nil, apperrors.NotFound("Agent not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		auth.ResourceAgents,
		agent.ID,
		auth.ActionRead,
	); err != nil {
		return nil, err
	}

	return agent, nil
}

func (s *agentService) createAgentWithVersion(
	ctx context.Context,
	projectID string,
	input CreateAgentInput,
) (*models.Agent, error) {
	var agent *models.Agent

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		created, err := s.agentsStore.Create(txCtx, &models.Agent{
			ProjectID:   projectID,
			Name:        input.Name,
			Description: input.Description,
		})
		if err != nil {
			return err
		}

		version, err := s.versionsStore.Create(txCtx, &models.AgentVersion{
			AgentID:              created.ID,
			Version:              1,
			ConfiguredModelID:    input.ConfiguredModelID,
			EnvironmentVersionID: input.EnvironmentVersionID,
			Spec:                 input.Spec,
		})
		if err != nil {
			return err
		}

		if err := s.agentsStore.SetCurrentVersion(txCtx, created.ID, version.ID); err != nil {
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

func validateAgentInput(input CreateAgentInput) error {
	switch {
	case strings.TrimSpace(input.Name) == "":
		return apperrors.InvalidRequest("Agent name is required.")
	case strings.TrimSpace(input.ConfiguredModelID) == "":
		return apperrors.InvalidRequest("Configured model ID is required.")
	case strings.TrimSpace(input.EnvironmentVersionID) == "":
		return apperrors.InvalidRequest("Environment version ID is required.")
	default:
		return nil
	}
}
