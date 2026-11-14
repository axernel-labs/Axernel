package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	supervisor "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	runworker "github.com/Stackdome/Axernel-Strands/internal/worker/run"
)

const (
	supervisorModelCredentialRef = "model-api-key"
	supervisorMCPCredentialRef   = "mcp-gateway-key"
)

type SupervisorRunAssignerSpec struct {
	RunsStore                stores.RunStore
	SessionsStore            stores.SessionStore
	AgentVersionsStore       stores.AgentVersionStore
	EnvironmentVersionsStore stores.EnvironmentVersionStore
	ModelsStore              stores.ConfiguredModelStore
	ProvidersStore           stores.ModelProviderStore
	OrganisationResolver     auth.OrganisationResolver
	SecretService            SecretService
	ModelGateway             ModelGatewayService
	MCPAccess                MCPAccessService
	Supervisor               SupervisorService
	GatewayEnabled           bool
	GatewayURL               string
}

type supervisorRunAssigner struct {
	sessionsStore            stores.SessionStore
	agentVersionsStore       stores.AgentVersionStore
	environmentVersionsStore stores.EnvironmentVersionStore
	organisationResolver     auth.OrganisationResolver
	supervisor               SupervisorService
	runsStore                stores.RunStore
	modelsStore              stores.ConfiguredModelStore
	providersStore           stores.ModelProviderStore
	secrets                  SecretService
	modelGateway             ModelGatewayService
	mcpAccess                MCPAccessService

	gatewayEnabled bool
	gatewayURL     string
}

type supervisorModelAccess struct {
	Model       supervisor.ModelSpec
	Credentials map[string]string
}

type supervisorAssignmentInput struct {
	Run           *models.Run
	Session       *models.Session
	AgentVersion  *models.AgentVersion
	Environment   *models.EnvironmentVersion
	Model         supervisor.ModelSpec
	RunnerSession *string
	Deadline      time.Time
}

func NewSupervisorRunAssigner(spec SupervisorRunAssignerSpec) runworker.SupervisorRunAssigner {
	return &supervisorRunAssigner{
		runsStore:                spec.RunsStore,
		sessionsStore:            spec.SessionsStore,
		agentVersionsStore:       spec.AgentVersionsStore,
		environmentVersionsStore: spec.EnvironmentVersionsStore,
		modelsStore:              spec.ModelsStore,
		providersStore:           spec.ProvidersStore,
		organisationResolver:     spec.OrganisationResolver,
		secrets:                  spec.SecretService,
		modelGateway:             spec.ModelGateway,
		mcpAccess:                spec.MCPAccess,
		supervisor:               spec.Supervisor,
		gatewayEnabled:           spec.GatewayEnabled,
		gatewayURL:               spec.GatewayURL,
	}
}

func (s *supervisorRunAssigner) Assign(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	instance *models.ComputeInstance,
) error {
	agentVersion, err := s.agentVersionsStore.Get(ctx, session.AgentVersionID)
	if err != nil {
		return err
	}

	environment, err := s.environmentVersionsStore.Get(ctx, instance.Spec.EnvironmentVersionID)
	if err != nil {
		return err
	}

	modelAccess, err := s.resolveRunModelAccess(ctx, run.ID, session, agentVersion)
	if err != nil {
		return err
	}

	mcpAccess, err := s.resolveRunMCPAccess(ctx, run.ID, agentVersion)
	if err != nil {
		return err
	}

	runnerSession, err := s.runnerSessionIDForAssignment(ctx, session, instance)
	if err != nil {
		return err
	}

	spec, err := buildSupervisorRunSpec(supervisorAssignmentInput{
		Run:           run,
		Session:       session,
		AgentVersion:  agentVersion,
		Environment:   environment,
		Model:         modelAccess.Model,
		RunnerSession: runnerSession,
		Deadline:      supervisorAssignmentDeadline(run),
	})
	if err != nil {
		return err
	}

	credentials := modelAccess.Credentials
	if mcpAccess != nil {
		spec.McpGateway = &supervisor.MCPGateway{
			Url:           mcpAccess.EndpointURL,
			CredentialRef: supervisorMCPCredentialRef,
		}
		credentials[supervisorMCPCredentialRef] = mcpAccess.Credential.Value
	}

	_, err = s.supervisor.AssignRun(ctx, instance, run.ID, supervisor.AssignRunRequest{
		Spec:        spec,
		Credentials: credentials,
	})
	return err
}

func (s *supervisorRunAssigner) ResupplyCredentials(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
	supervisorRun *supervisor.Run,
) error {
	session, err := s.sessionsStore.Get(ctx, run.SessionID)
	if err != nil {
		return err
	}

	agentVersion, err := s.agentVersionsStore.Get(ctx, session.AgentVersionID)
	if err != nil {
		return err
	}

	modelAccess, err := s.resolveRunModelAccess(ctx, run.ID, session, agentVersion)
	if err != nil {
		return err
	}

	if err := verifySavedModelRoute(supervisorRun.Spec.Model, modelAccess.Model); err != nil {
		return err
	}

	credentials := map[string]string{
		supervisorRun.Spec.Model.CredentialRef: modelAccess.Credentials[modelAccess.Model.CredentialRef],
	}

	if savedGateway := supervisorRun.Spec.McpGateway; savedGateway != nil {
		credential, err := s.resolveSavedMCPCredential(ctx, run.ID, *savedGateway)
		if err != nil {
			return err
		}

		credentials[savedGateway.CredentialRef] = credential
	}

	_, err = s.supervisor.AssignRun(ctx, instance, run.ID, supervisor.AssignRunRequest{
		Spec:        supervisorRun.Spec,
		Credentials: credentials,
	})
	return err
}

func (s *supervisorRunAssigner) resolveRunMCPAccess(
	ctx context.Context,
	runID string,
	agentVersion *models.AgentVersion,
) (*RunMCPAccess, error) {
	if len(agentVersion.Spec.MCPConnections) == 0 {
		return nil, nil
	}
	if !s.gatewayEnabled {
		return nil, apperrors.MCPAccessInvalid(
			"Direct MCP access is not supported yet; enable the gateway to use MCP connections.",
		)
	}
	return s.mcpAccess.InternalEnsureRunAccess(ctx, runID)
}

func (s *supervisorRunAssigner) resolveSavedMCPCredential(
	ctx context.Context,
	runID string,
	savedGateway supervisor.MCPGateway,
) (string, error) {
	if !s.gatewayEnabled {
		return "", apperrors.MCPAccessInvalid(
			"The saved assignment requires MCP gateway access, but the gateway is disabled.",
		)
	}

	access, err := s.mcpAccess.InternalEnsureRunAccess(ctx, runID)
	if err != nil {
		return "", err
	}
	if access == nil {
		return "", apperrors.MCPAccessInvalid(
			"The saved supervisor assignment requires MCP access, but none is available.",
		)
	}

	if access.EndpointURL != savedGateway.Url {
		return "", apperrors.MCPAccessInvalid(
			"The MCP gateway endpoint changed after supervisor assignment; credentials cannot be resupplied.",
		)
	}

	return access.Credential.Value, nil
}

func (s *supervisorRunAssigner) resolveRunModelAccess(
	ctx context.Context,
	runID string,
	session *models.Session,
	agentVersion *models.AgentVersion,
) (supervisorModelAccess, error) {
	organisationID, err := s.organisationResolver.OrganisationID(ctx, session.ProjectID)
	if err != nil {
		return supervisorModelAccess{}, err
	}

	return s.resolveModelAccess(ctx, runID, organisationID, agentVersion)
}

func (s *supervisorRunAssigner) resolveModelAccess(
	ctx context.Context,
	runID string,
	organisationID string,
	agentVersion *models.AgentVersion,
) (supervisorModelAccess, error) {
	model, err := s.modelsStore.Get(ctx, agentVersion.ConfiguredModelID)
	if err != nil {
		return supervisorModelAccess{}, err
	}

	if s.gatewayEnabled {
		return s.gatewayModelAccess(
			ctx, runID, organisationID, model, agentVersion.Spec.ModelSettings,
		)
	}

	return s.directModelAccess(ctx, model, agentVersion.Spec.ModelSettings)
}

func (s *supervisorRunAssigner) gatewayModelAccess(
	ctx context.Context,
	runID string,
	organisationID string,
	model *models.ConfiguredModel,
	settings models.AgentModelSettings,
) (supervisorModelAccess, error) {
	key, err := s.modelGateway.InternalEnsureRunVirtualKey(ctx, RunVirtualKeyInput{
		RunID:          runID,
		OrganisationID: organisationID,
		Model:          model,
	})
	if err != nil {
		return supervisorModelAccess{}, err
	}

	baseURL, err := url.JoinPath(s.gatewayURL, "openai")
	if err != nil {
		return supervisorModelAccess{}, fmt.Errorf("build model gateway URL: %w", err)
	}

	providerName := key.ProviderConfigs[0].ProviderName
	modelID := gatewayModelID(providerName, model.ModelID)

	return buildSupervisorModelAccess(model, settings, baseURL, modelID, key.Value), nil
}

func (s *supervisorRunAssigner) directModelAccess(
	ctx context.Context,
	model *models.ConfiguredModel,
	settings models.AgentModelSettings,
) (supervisorModelAccess, error) {
	provider, err := s.providersStore.Get(ctx, model.ProviderID)
	if err != nil {
		return supervisorModelAccess{}, err
	}

	if provider.APIFormat != models.ModelAPIFormatOpenAIChatCompletions {
		return supervisorModelAccess{}, apperrors.DirectModelAPIFormatUnsupported(string(provider.APIFormat))
	}

	apiKey, err := s.secrets.ResolveInternal(
		ctx, provider.OrgID, provider.CredentialSecretID, modelProviderAPIKey,
	)
	if err != nil {
		return supervisorModelAccess{}, err
	}

	return buildSupervisorModelAccess(model, settings, provider.BaseURL, model.ModelID, apiKey), nil
}

func buildSupervisorModelAccess(
	model *models.ConfiguredModel,
	settings models.AgentModelSettings,
	baseURL string,
	modelID string,
	credential string,
) supervisorModelAccess {
	return supervisorModelAccess{
		Model: supervisor.ModelSpec{
			BaseUrl:            baseURL,
			ModelId:            modelID,
			CredentialRef:      supervisorModelCredentialRef,
			ContextWindowLimit: model.Spec.ContextWindowLimit,
			MaxOutputTokens:    modelOutputTokenLimit(model, settings),
		},
		Credentials: map[string]string{
			supervisorModelCredentialRef: credential,
		},
	}
}

func modelOutputTokenLimit(model *models.ConfiguredModel, settings models.AgentModelSettings) *int32 {
	if settings.MaxOutputTokens != nil {
		return settings.MaxOutputTokens
	}
	return model.Spec.DefaultMaxOutputTokens
}

func gatewayModelID(providerName string, modelID string) string {
	return providerName + "/" + modelID
}

func buildSupervisorRunSpec(input supervisorAssignmentInput) (supervisor.RunSpec, error) {
	outputSchema, err := decodeOutputSchema(input.AgentVersion.Spec.OutputSchema)
	if err != nil {
		return supervisor.RunSpec{}, err
	}

	return supervisor.RunSpec{
		CheckpointEnabled: &input.Session.CheckpointEnabled,
		SessionId:         input.RunnerSession,
		Input:             buildSupervisorInput(input.Run.Spec.Input),
		Agent: supervisor.AgentSpec{
			Instructions:     input.AgentVersion.Spec.Instructions,
			OutputSchema:     outputSchema,
			EnvironmentTools: buildSupervisorEnvironmentTools(input.Environment.Spec.Tools),
		},
		Model:     input.Model,
		Artifacts: buildSupervisorArtifacts(input.AgentVersion.Spec.Artifacts),
		Limits: supervisor.RunLimits{
			MaxSteps:   input.AgentVersion.Spec.Limits.MaxSteps,
			DeadlineAt: input.Deadline,
		},
	}, nil
}

func buildSupervisorInput(input models.RunInput) supervisor.RunInput {
	if input.Reply == nil {
		return supervisor.RunInput{
			DataInput: &supervisor.DataInput{Data: input.Data},
		}
	}

	answers := make([]supervisor.ReplyAnswer, len(input.Reply.Answers))
	for index, answer := range input.Reply.Answers {
		answers[index] = supervisor.ReplyAnswer{
			QuestionId: answer.QuestionID,
			Value:      answer.Value,
		}
	}

	return supervisor.RunInput{
		ReplyInput: &supervisor.ReplyInput{
			Reply: supervisor.Reply{
				ToRunId: input.Reply.ToRunID,
				Answers: answers,
			},
		},
	}
}

func (s *supervisorRunAssigner) runnerSessionIDForAssignment(
	ctx context.Context,
	session *models.Session,
	instance *models.ComputeInstance,
) (*string, error) {
	restore := instance.Spec.CheckpointRestore
	if restore == nil {
		return session.Status.RunnerSessionID, nil
	}

	checkpointRun, err := s.runsStore.Get(ctx, restore.CheckpointRunID)
	if err != nil {
		return nil, err
	}
	checkpoint := checkpointRun.Status.Checkpoint
	if checkpoint == nil || checkpoint.RunnerSessionID == "" {
		return nil, apperrors.SessionStateUnavailable(session.ID)
	}
	return &checkpoint.RunnerSessionID, nil
}

func buildSupervisorEnvironmentTools(tools []models.EnvironmentTool) []supervisor.EnvironmentTool {
	result := make([]supervisor.EnvironmentTool, len(tools))
	for index, tool := range tools {
		result[index] = supervisor.EnvironmentTool{Name: tool.Name, Description: tool.Description}
	}
	return result
}

func buildSupervisorArtifacts(requirements []models.AgentArtifactRequirement) []supervisor.ArtifactRequirement {
	result := make([]supervisor.ArtifactRequirement, len(requirements))
	for index, requirement := range requirements {
		result[index] = supervisor.ArtifactRequirement{
			Name:     requirement.Name,
			FileName: requirement.FileName,
			Required: requirement.Required,
		}
		if requirement.MediaType != "" {
			result[index].MediaType = &requirement.MediaType
		}
	}
	return result
}

func decodeOutputSchema(schema json.RawMessage) (map[string]interface{}, error) {
	decoder := json.NewDecoder(bytes.NewReader(schema))
	decoder.UseNumber()
	var outputSchema map[string]interface{}
	if err := decoder.Decode(&outputSchema); err != nil {
		return nil, fmt.Errorf("decode agent output schema: %w", err)
	}
	return outputSchema, nil
}

func verifySavedModelRoute(saved supervisor.ModelSpec, current supervisor.ModelSpec) error {
	if saved.BaseUrl == current.BaseUrl && saved.ModelId == current.ModelId {
		return nil
	}

	return apperrors.ModelGatewayAccessInvalid(
		"The model route changed after supervisor assignment; credentials cannot be resupplied.",
	)
}

func supervisorAssignmentDeadline(run *models.Run) time.Time {
	timeout := time.Duration(run.Spec.TimeoutMinutes) * time.Minute
	return time.Now().Add(timeout + runworker.SupervisorPreparationAllowance)
}
