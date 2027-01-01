package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"time"

	supervisor "github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/internal/auth"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	runworker "github.com/axernel-labs/axernel/internal/worker/run"
	"github.com/samber/lo"
)

const (
	supervisorModelCredentialRef                   = "model-api-key"
	supervisorMCPCredentialRef                     = "mcp-gateway-key"
	supervisorEnvironmentSecretCredentialRefPrefix = "environment-secret-"
)

type SupervisorRunAssignerSpec struct {
	MaxArtifactsPerRun       int32
	RunCheckpointService     RunCheckpointService
	FileService              FileService
	SkillBundleService       SkillBundleService
	ComputeInstanceService   ComputeInstanceService
	SessionsStore            stores.SessionStore
	AgentVersionsStore       stores.AgentVersionStore
	EnvironmentVersionsStore stores.EnvironmentVersionStore
	ModelsStore              stores.ConfiguredModelStore
	ProvidersStore           stores.ModelProviderStore
	RunUsageStore            stores.RunUsageStore
	OrganisationResolver     auth.OrganisationResolver
	SecretService            SecretService
	ModelGateway             ModelGatewayService
	MCPAccess                MCPAccessService
	Supervisor               SupervisorService
	GatewayEnabled           bool
	GatewayURL               string
}

type supervisorRunAssigner struct {
	maxArtifactsPerRun       int32
	checkpointService        RunCheckpointService
	files                    FileService
	skillBundles             SkillBundleService
	computeInstances         ComputeInstanceService
	sessionsStore            stores.SessionStore
	agentVersionsStore       stores.AgentVersionStore
	environmentVersionsStore stores.EnvironmentVersionStore
	organisationResolver     auth.OrganisationResolver
	supervisor               SupervisorService
	modelsStore              stores.ConfiguredModelStore
	providersStore           stores.ModelProviderStore
	runUsageStore            stores.RunUsageStore
	secrets                  SecretService
	modelGateway             ModelGatewayService
	mcpAccess                MCPAccessService

	gatewayEnabled bool
	gatewayURL     string
}

type supervisorModelAccess struct {
	Model               supervisor.ModelSpec
	Credential          string
	GatewayVirtualKeyID *string
}

type supervisorAssignmentInput struct {
	DynamicArtifacts         *supervisor.DynamicArtifactPolicy
	SessionAttachments       []supervisor.PreparedAttachment
	RunAttachments           []supervisor.PreparedAttachment
	Skills                   []supervisor.SkillSource
	Run                      *models.Run
	CaptureCheckpointArchive bool
	AgentVersion             *models.AgentVersion
	Environment              *models.EnvironmentVersion
	ModelAccess              supervisorModelAccess
	MCPAccess                *RunMCPAccess
	EnvironmentSecrets       map[string]string
	RunnerSessionID          *string
	Deadline                 time.Time
}

func NewSupervisorRunAssigner(spec SupervisorRunAssignerSpec) runworker.SupervisorRunAssigner {
	return &supervisorRunAssigner{
		maxArtifactsPerRun:       spec.MaxArtifactsPerRun,
		checkpointService:        spec.RunCheckpointService,
		files:                    spec.FileService,
		skillBundles:             spec.SkillBundleService,
		computeInstances:         spec.ComputeInstanceService,
		sessionsStore:            spec.SessionsStore,
		agentVersionsStore:       spec.AgentVersionsStore,
		environmentVersionsStore: spec.EnvironmentVersionsStore,
		modelsStore:              spec.ModelsStore,
		providersStore:           spec.ProvidersStore,
		runUsageStore:            spec.RunUsageStore,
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
	strategy, err := s.checkpointService.Strategy(ctx, session)
	if err != nil {
		return err
	}

	agentVersion, err := s.agentVersionsStore.Get(ctx, session.AgentVersionID)
	if err != nil {
		return err
	}

	if len(agentVersion.Spec.Artifacts) > int(s.maxArtifactsPerRun) {
		return apperrors.ArtifactLimitExceeded(s.maxArtifactsPerRun)
	}

	dynamicArtifacts, err := s.resolveDynamicArtifacts(agentVersion.Spec.DynamicArtifacts)
	if err != nil {
		return err
	}

	environment, err := s.environmentVersionsStore.Get(ctx, instance.Spec.EnvironmentVersionID)
	if err != nil {
		return err
	}

	modelAccess, err := s.prepareRunModelAccess(ctx, run.ID, session, agentVersion)
	if err != nil {
		return err
	}

	if err := s.ensureRunUsage(ctx, run, session, agentVersion, modelAccess); err != nil {
		return err
	}

	mcpAccess, err := s.prepareRunMCPAccess(ctx, run.ID, agentVersion)
	if err != nil {
		return err
	}

	environmentSecrets, err := s.resolveEnvironmentSecretValues(ctx, session, agentVersion)
	if err != nil {
		return err
	}

	skills, err := s.skillBundles.InternalPrepareSupervisorSkills(
		ctx,
		instance,
		agentVersion.Spec.SkillBundles,
	)
	if err != nil {
		return err
	}

	sessionAttachments, err := s.prepareSessionAttachments(ctx, session, instance)
	if err != nil {
		return err
	}

	runAttachments, err := s.files.InternalPrepareRunAttachments(ctx, run, instance)
	if err != nil {
		return err
	}

	assignment, err := buildSupervisorAssignment(supervisorAssignmentInput{
		DynamicArtifacts:         dynamicArtifacts,
		SessionAttachments:       sessionAttachments,
		RunAttachments:           runAttachments,
		Skills:                   skills,
		Run:                      run,
		CaptureCheckpointArchive: strategy == models.CheckpointStrategyArchive,
		AgentVersion:             agentVersion,
		Environment:              environment,
		ModelAccess:              modelAccess,
		MCPAccess:                mcpAccess,
		EnvironmentSecrets:       environmentSecrets,
		RunnerSessionID:          session.Status.RunnerSessionID,
		Deadline:                 supervisorAssignmentDeadline(run),
	})
	if err != nil {
		return err
	}

	_, err = s.supervisor.AssignRun(ctx, instance, run.ID, assignment)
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

	modelAccess, err := s.prepareRunModelAccess(ctx, run.ID, session, agentVersion)
	if err != nil {
		return err
	}

	savedSpec := supervisorRun.Spec
	if err := verifySavedModelRoute(savedSpec.Model, modelAccess.Model); err != nil {
		return err
	}

	credentials := map[string]string{
		savedSpec.Model.CredentialRef: modelAccess.Credential,
	}

	if savedGateway := savedSpec.McpGateway; savedGateway != nil {
		credential, err := s.resolveSavedMCPCredential(ctx, run.ID, *savedGateway)
		if err != nil {
			return err
		}

		credentials[savedGateway.CredentialRef] = credential
	}

	if savedEnvironmentCredentials := savedSpec.GetEnvironmentCredentials(); len(savedEnvironmentCredentials) > 0 {
		values, err := s.resolveEnvironmentSecretValues(ctx, session, agentVersion)
		if err != nil {
			return err
		}
		for variable, reference := range savedEnvironmentCredentials {
			value, exists := values[variable]
			if !exists {
				return fmt.Errorf("session %s has no secret for saved environment variable %s", session.ID, variable)
			}
			credentials[reference.CredentialRef] = value
		}
	}

	_, err = s.supervisor.AssignRun(ctx, instance, run.ID, supervisor.AssignRunRequest{
		Spec:        savedSpec,
		Credentials: credentials,
	})
	return err
}

func (s *supervisorRunAssigner) resolveEnvironmentSecretValues(
	ctx context.Context,
	session *models.Session,
	agentVersion *models.AgentVersion,
) (map[string]string, error) {
	values, err := s.secrets.InternalDecryptEnvironmentSecrets(ctx, agentVersion.Spec.EnvironmentSecrets)
	if err != nil {
		return nil, err
	}
	if session.SecretID == nil {
		return values, nil
	}

	organisationID, err := s.organisationResolver.OrganisationID(ctx, session.ProjectID)
	if err != nil {
		return nil, err
	}
	sessionValues, err := s.secrets.ResolveInternalData(ctx, &organisationID, *session.SecretID)
	if err != nil {
		return nil, err
	}

	maps.Copy(values, sessionValues)
	return values, nil
}

func (s *supervisorRunAssigner) prepareRunMCPAccess(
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

func (s *supervisorRunAssigner) ensureRunUsage(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	agentVersion *models.AgentVersion,
	modelAccess supervisorModelAccess,
) error {
	usage := &models.RunUsage{
		RunID:               run.ID,
		SessionID:           session.ID,
		ProjectID:           session.ProjectID,
		ConfiguredModelID:   agentVersion.ConfiguredModelID,
		GatewayVirtualKeyID: modelAccess.GatewayVirtualKeyID,
	}
	if s.gatewayEnabled {
		usage.State = models.RunUsageStatePending
	} else {
		usage.State = models.RunUsageStateUnavailable
		usage.UnavailableReason = lo.ToPtr(models.RunUsageUnavailableDirectModelAccess)
	}
	return s.runUsageStore.Ensure(ctx, usage)
}

func (s *supervisorRunAssigner) prepareRunModelAccess(
	ctx context.Context,
	runID string,
	session *models.Session,
	agentVersion *models.AgentVersion,
) (supervisorModelAccess, error) {
	organisationID, err := s.organisationResolver.OrganisationID(ctx, session.ProjectID)
	if err != nil {
		return supervisorModelAccess{}, err
	}

	model, err := s.modelsStore.Get(ctx, agentVersion.ConfiguredModelID)
	if err != nil {
		return supervisorModelAccess{}, err
	}
	if err := checkModelUsable(model); err != nil {
		return supervisorModelAccess{}, err
	}

	settings := agentVersion.Spec.ModelSettings
	if s.gatewayEnabled {
		return s.prepareGatewayModelAccess(ctx, runID, organisationID, model, settings)
	}

	return s.resolveDirectModelAccess(ctx, model, settings)
}

func (s *supervisorRunAssigner) prepareGatewayModelAccess(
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

	access := buildSupervisorModelAccess(model, settings, baseURL, modelID, key.Value)
	access.GatewayVirtualKeyID = &key.ID
	return access, nil
}

func (s *supervisorRunAssigner) resolveDirectModelAccess(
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
		ctx, provider.OrgID, *provider.CredentialSecretID, modelProviderAPIKey,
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
		Credential: credential,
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

func (s *supervisorRunAssigner) prepareSessionAttachments(
	ctx context.Context,
	session *models.Session,
	instance *models.ComputeInstance,
) ([]supervisor.PreparedAttachment, error) {
	if len(session.Attachments) == 0 {
		return nil, nil
	}
	if !needsSessionAttachmentUpload(instance) {
		return s.files.InternalDescribeSessionAttachments(ctx, session)
	}

	uploaded, err := s.files.InternalUploadSessionAttachments(ctx, session, instance)
	if err != nil {
		return nil, err
	}
	if err := s.computeInstances.InternalRecordSessionAttachmentsStaged(ctx, instance.ID); err != nil {
		return nil, err
	}
	return uploaded, nil
}

func needsSessionAttachmentUpload(instance *models.ComputeInstance) bool {
	return instance.Spec.CheckpointRestore == nil && !instance.Status.SessionAttachmentsStaged()
}

func buildSupervisorAssignment(input supervisorAssignmentInput) (supervisor.AssignRunRequest, error) {
	outputSchema, err := decodeOutputSchema(input.AgentVersion.Spec.OutputSchema)
	if err != nil {
		return supervisor.AssignRunRequest{}, err
	}

	assignment := supervisor.AssignRunRequest{
		Spec: supervisor.RunSpec{
			CaptureCheckpointArchive: input.CaptureCheckpointArchive,
			SessionId:                input.RunnerSessionID,
			Input:                    buildSupervisorInput(input.Run.Spec.Input, input.SessionAttachments, input.RunAttachments),
			Agent: supervisor.AgentSpec{
				Runner:           string(input.AgentVersion.Spec.Harness),
				BuiltinTools:     input.AgentVersion.Spec.BuiltinTools.Names(),
				Instructions:     input.AgentVersion.Spec.Instructions,
				OutputSchema:     outputSchema,
				EnvironmentTools: buildSupervisorEnvironmentTools(input.Environment.Spec.Tools),
				Skills:           input.Skills,
			},
			Model:            input.ModelAccess.Model,
			Artifacts:        buildSupervisorArtifacts(input.AgentVersion.Spec.Artifacts),
			DynamicArtifacts: input.DynamicArtifacts,
			Limits: supervisor.RunLimits{
				MaxSteps:   input.AgentVersion.Spec.Limits.MaxSteps,
				DeadlineAt: input.Deadline,
			},
		},
		Credentials: map[string]string{
			input.ModelAccess.Model.CredentialRef: input.ModelAccess.Credential,
		},
	}

	if input.MCPAccess != nil {
		assignment.Spec.McpGateway = &supervisor.MCPGateway{
			Url:           input.MCPAccess.EndpointURL,
			CredentialRef: supervisorMCPCredentialRef,
		}
		assignment.Credentials[supervisorMCPCredentialRef] = input.MCPAccess.Credential.Value
	}

	if len(input.EnvironmentSecrets) > 0 {
		environmentCredentials := make(map[string]supervisor.CredentialReference, len(input.EnvironmentSecrets))
		for variable, value := range input.EnvironmentSecrets {
			credentialRef := environmentSecretCredentialRef(variable)
			environmentCredentials[variable] = supervisor.CredentialReference{CredentialRef: credentialRef}
			assignment.Credentials[credentialRef] = value
		}
		assignment.Spec.EnvironmentCredentials = &environmentCredentials
	}

	return assignment, nil
}

func environmentSecretCredentialRef(variable string) string {
	return supervisorEnvironmentSecretCredentialRefPrefix + variable
}

func buildSupervisorInput(
	input models.RunInput,
	sessionAttachments []supervisor.PreparedAttachment,
	runAttachments []supervisor.PreparedAttachment,
) supervisor.RunInput {
	if input.Reply == nil {
		return supervisor.RunInput{
			DataInput: &supervisor.DataInput{
				Data:               input.Data,
				SessionAttachments: sessionAttachments,
				Attachments:        runAttachments,
			},
		}
	}

	answers := lo.Map(input.Reply.Answers, func(answer models.RunReplyAnswer, _ int) supervisor.ReplyAnswer {
		return supervisor.ReplyAnswer{
			QuestionId: answer.QuestionID,
			Value:      answer.Value,
		}
	})

	return supervisor.RunInput{
		ReplyInput: &supervisor.ReplyInput{
			SessionAttachments: sessionAttachments,
			Attachments:        runAttachments,
			Reply: supervisor.Reply{
				ToRunId: input.Reply.ToRunID,
				Answers: answers,
			},
		},
	}
}

func buildSupervisorEnvironmentTools(tools []models.EnvironmentTool) []supervisor.EnvironmentTool {
	return lo.Map(tools, func(tool models.EnvironmentTool, _ int) supervisor.EnvironmentTool {
		return supervisor.EnvironmentTool{
			Name:        tool.Name,
			Description: tool.Description,
		}
	})
}

func (s *supervisorRunAssigner) resolveDynamicArtifacts(
	policy *models.DynamicArtifactPolicy,
) (*supervisor.DynamicArtifactPolicy, error) {
	if policy == nil {
		return nil, nil
	}

	maximum := s.maxArtifactsPerRun
	if policy.MaxFiles != nil {
		maximum = min(*policy.MaxFiles, maximum)
	}

	if policy.MinFiles > maximum {
		return nil, apperrors.ArtifactLimitExceeded(s.maxArtifactsPerRun)
	}

	return &supervisor.DynamicArtifactPolicy{
		MinFiles: policy.MinFiles,
		MaxFiles: &maximum,
	}, nil
}

func buildSupervisorArtifacts(requirements []models.AgentArtifactRequirement) []supervisor.ArtifactRequirement {
	return lo.Map(requirements, func(
		requirement models.AgentArtifactRequirement,
		_ int,
	) supervisor.ArtifactRequirement {
		artifact := supervisor.ArtifactRequirement{
			Name:     requirement.Name,
			FileName: requirement.FileName,
			Required: requirement.Required,
		}

		if requirement.MediaType != "" {
			artifact.MediaType = &requirement.MediaType
		}

		return artifact
	})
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
	return time.Now().UTC().Add(timeout + runworker.SupervisorPreparationAllowance)
}
