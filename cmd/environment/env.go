package environment

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/auth/casbin"
	"github.com/axernel-labs/axernel/internal/auth/policy"
	"github.com/axernel-labs/axernel/internal/checkpoints/archive"
	"github.com/axernel-labs/axernel/internal/checkpoints/snapshots"
	"github.com/axernel-labs/axernel/internal/compute"
	"github.com/axernel-labs/axernel/internal/config"
	"github.com/axernel-labs/axernel/internal/db"
	"github.com/axernel-labs/axernel/internal/github"
	"github.com/axernel-labs/axernel/internal/mcpclient"
	"github.com/axernel-labs/axernel/internal/modelcredentials"
	"github.com/axernel-labs/axernel/internal/services"
	"github.com/axernel-labs/axernel/internal/stores/pgstore"
	agentvalidator "github.com/axernel-labs/axernel/internal/validator/agent"
	apitokenvalidator "github.com/axernel-labs/axernel/internal/validator/apitoken"
	environmentvalidator "github.com/axernel-labs/axernel/internal/validator/environment"
	mcpauthorizationvalidator "github.com/axernel-labs/axernel/internal/validator/mcpauthorization"
	mcpconnectionvalidator "github.com/axernel-labs/axernel/internal/validator/mcpconnection"
	mcpcredentialsvalidator "github.com/axernel-labs/axernel/internal/validator/mcpcredentials"
	modelusagepolicyvalidator "github.com/axernel-labs/axernel/internal/validator/modelusagepolicy"
	projectsecretvalidator "github.com/axernel-labs/axernel/internal/validator/projectsecret"
	runvalidator "github.com/axernel-labs/axernel/internal/validator/run"
	skillbundlevalidator "github.com/axernel-labs/axernel/internal/validator/skillbundle"
	"github.com/axernel-labs/axernel/pkg/logger"
)

type environmentImpl struct {
	*Env
}

func newEnvironment(name string) *environmentImpl {
	return &environmentImpl{
		Env: &Env{
			Name:   name,
			Config: config.NewApplicationConfig(),
			Logger: logger.NewLogger(),
		},
	}
}

func (e *environmentImpl) Environment() *Env {
	return e.Env
}

func (e *environmentImpl) Init(ctx context.Context) error {
	if err := e.Config.LoadEnvVariables(); err != nil {
		return fmt.Errorf("load application configuration: %w", err)
	}
	if err := e.Config.Validate(); err != nil {
		return fmt.Errorf("validate application configuration: %w", err)
	}

	encryptionService, err := services.NewEncryptionService(services.EncryptionServiceSpec{
		EncryptionKey: e.Config.EncryptionKey,
	})
	if err != nil {
		return fmt.Errorf("initialize encryption: %w", err)
	}

	if err := e.initializeDatabase(ctx); err != nil {
		return err
	}
	if err := e.initializePolicyManager(ctx); err != nil {
		return err
	}
	if err := e.initializeStorage(ctx); err != nil {
		return err
	}

	if e.Config.GatewayEnabled {
		e.initializeBifrost()
	}
	e.initializeWorkerManager()
	e.initializeServices(encryptionService)
	if err := e.registerWorkers(); err != nil {
		return err
	}
	if err := e.seedPlatformResources(ctx); err != nil {
		return err
	}

	if err := e.WorkerManager.Start(); err != nil {
		return fmt.Errorf("start worker manager: %w", err)
	}
	return nil
}

func (e *environmentImpl) InitDatabase(ctx context.Context) error {
	e.Config.Database.LoadEnvVariables()
	if err := e.Config.Database.Validate(); err != nil {
		return fmt.Errorf("validate database configuration: %w", err)
	}
	return e.initializeDatabase(ctx)
}

func (e *environmentImpl) InitPolicies(ctx context.Context) error {
	if err := e.InitDatabase(ctx); err != nil {
		return err
	}
	if value, found := config.EnvPolicyRefreshIntervalSeconds.Lookup(); found {
		e.Config.PolicyRefreshInterval = time.Duration(value) * time.Second
	}
	return e.initializePolicyManager(ctx)
}

func (e *environmentImpl) initializeDatabase(ctx context.Context) error {
	if e.DBSession != nil {
		return nil
	}

	session, err := db.NewSession(ctx, *e.Config.Database)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	e.DBSession = session
	return nil
}

func (e *environmentImpl) initializePolicyManager(ctx context.Context) error {
	manager, err := casbin.NewManager(ctx, casbin.ManagerSpec{
		SessionFactory:  e.DBSession,
		RefreshInterval: e.Config.PolicyRefreshInterval,
		Defaults:        policy.Defaults(),
	})
	if err != nil {
		return fmt.Errorf("initialize policy manager: %w", err)
	}
	e.PolicyManager = manager
	return nil
}

func (e *environmentImpl) initializeServices(encryption services.EncryptionService) {
	organisationResolver := pgstore.NewOrganisationResolver(pgstore.OrganisationResolverSpec{
		SessionFactory: e.DBSession,
	})
	permissionService := auth.NewPermissionService(auth.PermissionServiceSpec{
		Policies:             e.PolicyManager,
		OrganisationResolver: organisationResolver,
	})

	filesStore := pgstore.NewFileStore(pgstore.FileStoreSpec{
		SessionFactory: e.DBSession,
	})

	organisationSecretStore := pgstore.NewOrganisationSecretStore(pgstore.OrganisationSecretStoreSpec{
		SessionFactory: e.DBSession,
	})
	mcpConnectionsStore := pgstore.NewMCPConnectionStore(pgstore.MCPConnectionStoreSpec{
		SessionFactory: e.DBSession,
	})
	mcpAuthorizationsStore := pgstore.NewMCPAuthorizationStore(pgstore.MCPAuthorizationStoreSpec{
		SessionFactory: e.DBSession,
	})
	providerStore := pgstore.NewModelProviderStore(pgstore.ModelProviderStoreSpec{
		SessionFactory: e.DBSession,
	})
	computeProviderStore := pgstore.NewComputeProviderStore(pgstore.ComputeProviderStoreSpec{
		SessionFactory: e.DBSession,
	})
	computeInstanceStore := pgstore.NewComputeInstanceStore(pgstore.ComputeInstanceStoreSpec{
		SessionFactory: e.DBSession,
	})
	modelStore := pgstore.NewConfiguredModelStore(pgstore.ConfiguredModelStoreSpec{
		SessionFactory: e.DBSession,
	})
	environmentStore := pgstore.NewEnvironmentStore(pgstore.EnvironmentStoreSpec{
		SessionFactory: e.DBSession,
	})
	environmentVersionStore := pgstore.NewEnvironmentVersionStore(pgstore.EnvironmentVersionStoreSpec{
		SessionFactory: e.DBSession,
	})
	agentStore := pgstore.NewAgentStore(pgstore.AgentStoreSpec{
		SessionFactory: e.DBSession,
	})
	agentVersionStore := pgstore.NewAgentVersionStore(pgstore.AgentVersionStoreSpec{
		SessionFactory: e.DBSession,
	})
	sessionStore := pgstore.NewSessionStore(pgstore.SessionStoreSpec{
		SessionFactory: e.DBSession,
	})
	atomicExecutor := pgstore.NewAtomicExecutor(pgstore.AtomicExecutorSpec{
		SessionFactory: e.DBSession,
	})
	userStore := pgstore.NewUserStore(pgstore.UserStoreSpec{SessionFactory: e.DBSession})
	refreshTokenStore := pgstore.NewRefreshTokenStore(pgstore.RefreshTokenStoreSpec{SessionFactory: e.DBSession})
	cliLoginAttemptStore := pgstore.NewCLILoginAttemptStore(pgstore.CLILoginAttemptStoreSpec{
		SessionFactory: e.DBSession,
	})
	organisationStore := pgstore.NewOrganisationStore(pgstore.OrganisationStoreSpec{SessionFactory: e.DBSession})
	projectStore := pgstore.NewProjectStore(pgstore.ProjectStoreSpec{SessionFactory: e.DBSession})
	organisationMembershipStore := pgstore.NewOrganisationMembershipStore(
		pgstore.OrganisationMembershipStoreSpec{SessionFactory: e.DBSession},
	)
	projectMembershipStore := pgstore.NewProjectMembershipStore(pgstore.ProjectMembershipStoreSpec{SessionFactory: e.DBSession})
	apiTokenStore := pgstore.NewAPITokenStore(pgstore.APITokenStoreSpec{SessionFactory: e.DBSession})
	membershipWriter := services.NewMembershipWriter(services.MembershipWriterSpec{
		Organisations:           organisationStore,
		OrganisationMemberships: organisationMembershipStore,
		ProjectMemberships:      projectMembershipStore,
		APITokens:               apiTokenStore,
		RoleBindings:            e.PolicyManager,
		AtomicExecutor:          atomicExecutor,
		Logger:                  e.Logger,
	})
	organisationOnboarding := services.NewOrganisationOnboarding(services.OrganisationOnboardingSpec{
		Users:          userStore,
		Organisations:  organisationStore,
		Projects:       projectStore,
		Memberships:    membershipWriter,
		AtomicExecutor: atomicExecutor,
	})
	organisationService := services.NewOrganisationService(services.OrganisationServiceSpec{
		Organisations:           organisationStore,
		OrganisationMemberships: organisationMembershipStore,
		PermissionService:       permissionService,
	})
	runUsageStore := pgstore.NewRunUsageStore(pgstore.RunUsageStoreSpec{
		SessionFactory: e.DBSession,
	})
	projectService := services.NewProjectService(services.ProjectServiceSpec{
		RunUsage:          runUsageStore,
		Projects:          projectStore,
		PermissionService: permissionService,
	})
	organisationMemberService := services.NewOrganisationMemberService(services.OrganisationMemberServiceSpec{
		Users:                   userStore,
		OrganisationMemberships: organisationMembershipStore,
		Memberships:             membershipWriter,
		PermissionService:       permissionService,
	})
	projectMemberService := services.NewProjectMemberService(services.ProjectMemberServiceSpec{
		Users:              userStore,
		Projects:           projectStore,
		ProjectMemberships: projectMembershipStore,
		Memberships:        membershipWriter,
		PermissionService:  permissionService,
	})
	var gitHubOAuth services.GitHubOAuthClient
	if e.Config.GitHubSignIn.Enabled() {
		gitHubOAuth = github.NewOAuthClient(github.OAuthClientSpec{
			ClientID:     e.Config.GitHubSignIn.ClientID,
			ClientSecret: e.Config.GitHubSignIn.ClientSecret,
			CallbackURL:  e.Config.GitHubSignIn.CallbackURL,
			WebURL:       e.Config.GitHubSignIn.WebURL,
			APIURL:       e.Config.GitHubSignIn.APIURL,
			HTTPClient:   &http.Client{Timeout: 10 * time.Second},
		})
	}
	authenticationService := services.NewAuthenticationService(services.AuthenticationServiceSpec{
		Users:              userStore,
		RefreshTokens:      refreshTokenStore,
		LinkedAccounts:     pgstore.NewLinkedAccountStore(pgstore.LinkedAccountStoreSpec{SessionFactory: e.DBSession}),
		AccessTokenService: auth.NewAccessTokenService([]byte(e.Config.JWTSecret)),
		HMACSigner:         auth.NewHMACSigner([]byte(e.Config.JWTSecret), auth.OAuthSignInAttemptSigningPurpose),
		GitHubOAuth:        gitHubOAuth,
		AtomicExecutor:     atomicExecutor,
		Onboarding:         organisationOnboarding,
		SignupEnabled:      !e.Config.SignupDisabled,
	})
	e.APITokenAuthenticator = auth.NewAPITokenAuthenticator(
		pgstore.NewAPITokenResolver(pgstore.APITokenResolverSpec{SessionFactory: e.DBSession}),
	)
	apiTokenValidator := apitokenvalidator.NewAPITokenValidator(apitokenvalidator.APITokenValidatorSpec{
		OrganisationResolver: organisationResolver,
		PermissionService:    permissionService,
	})
	apiTokenService := services.NewAPITokenService(services.APITokenServiceSpec{
		APITokens:               apiTokenStore,
		Organisations:           organisationStore,
		OrganisationMemberships: organisationMembershipStore,
		AtomicExecutor:          atomicExecutor,
		Validator:               apiTokenValidator,
		PermissionService:       permissionService,
	})
	cliLoginService := services.NewCLILoginService(services.CLILoginServiceSpec{
		Attempts:          cliLoginAttemptStore,
		PermissionService: permissionService,
		TokenValidator:    apiTokenValidator,
		APITokens:         apiTokenService,
		AtomicExecutor:    atomicExecutor,
	})
	userService := services.NewUserService(services.UserServiceSpec{
		Users:          userStore,
		RefreshTokens:  refreshTokenStore,
		AtomicExecutor: atomicExecutor,
	})

	skillBundlesStore := pgstore.NewSkillBundleStore(pgstore.SkillBundleStoreSpec{
		SessionFactory: e.DBSession,
	})
	skillBundleVersionsStore := pgstore.NewSkillBundleVersionStore(pgstore.SkillBundleVersionStoreSpec{
		SessionFactory: e.DBSession,
	})
	skillBundleValidator := skillbundlevalidator.NewSkillBundleValidator(
		skillbundlevalidator.SkillBundleValidatorSpec{
			FilesStore: filesStore,
		},
	)
	secretService := services.NewSecretService(services.SecretServiceSpec{
		PermissionService:       permissionService,
		OrganisationSecretStore: organisationSecretStore,
		ProjectSecretStore: pgstore.NewProjectSecretStore(pgstore.ProjectSecretStoreSpec{
			SessionFactory: e.DBSession,
		}),
		ProjectSecretVersionStore: pgstore.NewProjectSecretVersionStore(pgstore.ProjectSecretVersionStoreSpec{
			SessionFactory: e.DBSession,
		}),
		EncryptionService: encryption,
		Validator:         projectsecretvalidator.NewProjectSecretValidator(),
		AtomicExecutor:    atomicExecutor,
	})

	mcpConnectionValidator := mcpconnectionvalidator.NewMCPConnectionValidator(
		mcpconnectionvalidator.MCPConnectionValidatorSpec{
			OrganisationSecretsStore: organisationSecretStore,
		},
	)
	mcpConnectionService := services.NewMCPConnectionService(services.MCPConnectionServiceSpec{
		AuthorizationsStore:  mcpAuthorizationsStore,
		OrganisationResolver: organisationResolver,
		MCPClient: mcpclient.NewClient(mcpclient.ClientSpec{
			HTTPClient: &http.Client{Timeout: 30 * time.Second},
		}),
		PermissionService: permissionService,
		ConnectionsStore:  mcpConnectionsStore,
		SecretService:     secretService,
		Validator:         mcpConnectionValidator,
		AtomicExecutor:    atomicExecutor,
	})

	mcpAuthorizationValidator := mcpauthorizationvalidator.NewMCPAuthorizationValidator(
		mcpauthorizationvalidator.MCPAuthorizationValidatorSpec{
			ConnectionsStore:     mcpConnectionsStore,
			OrganisationResolver: organisationResolver,
		},
	)
	runStore := pgstore.NewRunStore(pgstore.RunStoreSpec{SessionFactory: e.DBSession})
	checkpointStore := pgstore.NewRunCheckpointStore(pgstore.RunCheckpointStoreSpec{SessionFactory: e.DBSession})
	mcpAuthorizationService := services.NewMCPAuthorizationService(services.MCPAuthorizationServiceSpec{
		PermissionService:    permissionService,
		AuthorizationsStore:  mcpAuthorizationsStore,
		RunsStore:            runStore,
		ConnectionsStore:     mcpConnectionsStore,
		ConnectionService:    mcpConnectionService,
		OrganisationResolver: organisationResolver,
		SecretService:        secretService,
		Validator:            mcpAuthorizationValidator,
		AtomicExecutor:       atomicExecutor,
		OAuthGateway:         e.BifrostClient,
		GatewayEnabled:       e.Config.GatewayEnabled,
	})

	preloadsStore := pgstore.NewImagePreloadStore(pgstore.ImagePreloadStoreSpec{
		SessionFactory: e.DBSession,
	})
	imagePreloadService := services.NewImagePreloadService(services.ImagePreloadServiceSpec{
		ImagePreloadStore: preloadsStore,
		Enqueuer:          e.WorkerManager,
	})

	environmentService := services.NewEnvironmentService(services.EnvironmentServiceSpec{
		PermissionService:       permissionService,
		EnvironmentStore:        environmentStore,
		EnvironmentVersionStore: environmentVersionStore,
		Validator:               environmentvalidator.NewEnvironmentValidator(),
		AtomicExecutor:          atomicExecutor,
		ImagePreloads:           imagePreloadService,
	})

	policyStore := pgstore.NewModelUsagePolicyStore(pgstore.ModelUsagePolicyStoreSpec{
		SessionFactory: e.DBSession,
	})
	modelUsagePolicyService := services.NewModelUsagePolicyService(services.ModelUsagePolicyServiceSpec{
		GatewayEnabled: e.Config.GatewayEnabled,
		PoliciesStore:  policyStore,
		Validator:      modelusagepolicyvalidator.NewModelUsagePolicyValidator(),
		AtomicExecutor: atomicExecutor,
		Enqueuer:       e.WorkerManager,
	})

	var modelGatewayService services.ModelGatewayService
	if e.Config.GatewayEnabled {
		modelGatewayService = services.NewModelGatewayService(services.ModelGatewayServiceSpec{
			ProvidersStore: providerStore,
			ModelsStore:    modelStore,
			PoliciesStore:  policyStore,
			SecretService:  secretService,
			Gateway:        e.BifrostClient,
			CredentialChecker: modelcredentials.NewChecker(modelcredentials.CheckerSpec{
				AllowPrivateNetwork: e.Config.ModelProviderAllowPrivateNetwork,
			}),
			AllowPrivateNetwork: e.Config.ModelProviderAllowPrivateNetwork,
		})
	}

	var runUsageService services.RunUsageService
	if e.Config.GatewayEnabled {
		runUsageService = services.NewRunUsageService(services.RunUsageServiceSpec{
			RunUsageStore: runUsageStore,
			Gateway:       e.BifrostClient,
			Enqueuer:      e.WorkerManager,
		})
	}

	modelProviderService := services.NewModelProviderService(services.ModelProviderServiceSpec{
		GatewayEnabled:     e.Config.GatewayEnabled,
		PermissionService:  permissionService,
		ModelProviderStore: providerStore,
		SecretService:      secretService,
		AtomicExecutor:     atomicExecutor,
		Enqueuer:           e.WorkerManager,
		RunStore:           runStore,
	})

	configuredModelService := services.NewConfiguredModelService(services.ConfiguredModelServiceSpec{
		PermissionService:    permissionService,
		ConfiguredModelStore: modelStore,
		ModelProviderStore:   providerStore,
		AtomicExecutor:       atomicExecutor,
		RunStore:             runStore,
		ProviderSynchronizer: modelProviderService,
	})

	agentService := services.NewAgentService(services.AgentServiceSpec{
		SkillBundlesStore:        skillBundlesStore,
		SkillBundleVersionsStore: skillBundleVersionsStore,
		MCPConnectionsStore:      mcpConnectionsStore,
		AgentValidator:           agentvalidator.NewAgentValidator(e.Config.MaxArtifactsPerRun),
		PermissionService:        permissionService,
		OrganisationResolver:     organisationResolver,
		AgentStore:               agentStore,
		AgentVersionStore:        agentVersionStore,
		ConfiguredModelStore:     modelStore,
		EnvironmentVersionStore:  environmentVersionStore,
		SecretService:            secretService,
		AtomicExecutor:           atomicExecutor,
	})

	computeProviderService := services.NewComputeProviderService(services.ComputeProviderServiceSpec{
		PermissionService:    permissionService,
		ComputeProviderStore: computeProviderStore,
		ComputeInstanceStore: computeInstanceStore,
		SecretService:        secretService,
		AtomicExecutor:       atomicExecutor,
		CredentialVerifier:   compute.CredentialVerifier{},
	})

	computeProviderOperationsService := services.NewComputeProviderOperationsService(
		services.ComputeProviderOperationsServiceSpec{
			SessionsStore:            sessionStore,
			OrganisationResolver:     organisationResolver,
			SecretService:            secretService,
			ProvidersStore:           computeProviderStore,
			EnvironmentVersionsStore: environmentVersionStore,
		},
	)

	fileService := services.NewFileService(services.FileServiceSpec{
		ComputeProvider:      computeProviderOperationsService,
		FilesStore:           filesStore,
		PermissionService:    permissionService,
		OrganisationResolver: organisationResolver,
		StorageBackend:       e.StorageBackend,
		MaxFileSizeBytes:     e.Config.MaxFileSizeBytes,
	})

	skillBundleService := services.NewSkillBundleService(services.SkillBundleServiceSpec{
		FilesStore:        filesStore,
		StorageBackend:    e.StorageBackend,
		ComputeProvider:   computeProviderOperationsService,
		BundlesStore:      skillBundlesStore,
		VersionsStore:     skillBundleVersionsStore,
		FileService:       fileService,
		PermissionService: permissionService,
		Validator:         skillBundleValidator,
		AtomicExecutor:    atomicExecutor,
	})

	sessionMCPCredentialsStore := pgstore.NewSessionMCPCredentialsStore(pgstore.SessionMCPCredentialsStoreSpec{
		SessionFactory: e.DBSession,
	})
	mcpCredentialsValidator := mcpcredentialsvalidator.NewMCPCredentialsValidator(
		mcpcredentialsvalidator.MCPCredentialsValidatorSpec{
			ConnectionsStore:    mcpConnectionsStore,
			AuthorizationsStore: mcpAuthorizationsStore,
		},
	)

	runMCPCredentialsStore := pgstore.NewRunMCPCredentialsStore(pgstore.RunMCPCredentialsStoreSpec{
		SessionFactory: e.DBSession,
	})
	runService := services.NewRunService(services.RunServiceSpec{
		RunCheckpointStore:         checkpointStore,
		FileService:                fileService,
		MCPAuthorizationsStore:     mcpAuthorizationsStore,
		MCPCredentialsValidator:    mcpCredentialsValidator,
		MCPConnectionsStore:        mcpConnectionsStore,
		SessionMCPCredentialsStore: sessionMCPCredentialsStore,
		RunMCPCredentialsStore:     runMCPCredentialsStore,
		OrganisationResolver:       organisationResolver,
		SecretService:              secretService,
		Logger:                     e.Logger,
		Enqueuer:                   e.WorkerManager,
		PermissionService:          permissionService,
		RunStore:                   runStore,
		RunUsageStore:              runUsageStore,
		SessionStore:               sessionStore,
		AgentVersionStore:          agentVersionStore,
		ConfiguredModelStore:       modelStore,
		Validator:                  runvalidator.NewRunValidator(runvalidator.RunValidatorSpec{RunStore: runStore}),
		AtomicExecutor:             atomicExecutor,
	})

	computeInstanceService := services.NewComputeInstanceService(services.ComputeInstanceServiceSpec{
		RunEnqueuer:          runService,
		Logger:               e.Logger,
		SecretService:        secretService,
		OrganisationResolver: organisationResolver,
		ComputeInstanceStore: computeInstanceStore,
		ComputeProviderStore: computeProviderStore,
		SessionStore:         sessionStore,
		AgentVersionStore:    agentVersionStore,
		AtomicExecutor:       atomicExecutor,
		Enqueuer:             e.WorkerManager,
	})

	sessionService := services.NewSessionService(services.SessionServiceSpec{
		MCPCredentialsValidator:    mcpCredentialsValidator,
		SessionMCPCredentialsStore: sessionMCPCredentialsStore,
		SecretService:              secretService,
		AtomicExecutor:             atomicExecutor,
		RunStore:                   runStore,
		RunUsageStore:              runUsageStore,
		PermissionService:          permissionService,
		SessionStore:               sessionStore,
		AgentVersionStore:          agentVersionStore,
		EnvironmentVersionStore:    environmentVersionStore,
		OrganisationResolver:       organisationResolver,
		ComputeProviderService:     computeProviderService,
		ComputeInstanceService:     computeInstanceService,
		FileService:                fileService,
	})

	artifactStore := pgstore.NewArtifactStore(pgstore.ArtifactStoreSpec{SessionFactory: e.DBSession})
	artifactService := services.NewArtifactService(services.ArtifactServiceSpec{
		RunService:                       runService,
		PermissionService:                permissionService,
		ArtifactStore:                    artifactStore,
		RunStore:                         runStore,
		SessionStore:                     sessionStore,
		ComputeInstanceStore:             computeInstanceStore,
		OrganisationResolver:             organisationResolver,
		AtomicExecutor:                   atomicExecutor,
		StorageBackend:                   e.StorageBackend,
		ComputeProviderOperationsService: computeProviderOperationsService,
	})

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 30 * time.Second
	supervisorService := services.NewSupervisorService(services.SupervisorServiceSpec{
		ComputeProvider:      computeProviderOperationsService,
		SessionsStore:        sessionStore,
		OrganisationResolver: organisationResolver,
		SecretService:        secretService,
		HTTPClient:           &http.Client{Transport: transport},
	})

	archiveBackend := archive.NewBackend(archive.BackendSpec{
		ComputeProvider:      computeProviderOperationsService,
		OrganisationResolver: organisationResolver,
		Supervisor:           supervisorService,
		StorageBackend:       e.StorageBackend,
	})

	snapshotBackend := snapshots.NewBackend(snapshots.BackendSpec{
		ComputeProvider: computeProviderOperationsService,
		Supervisor:      supervisorService,
	})

	runCheckpointService := services.NewRunCheckpointService(services.RunCheckpointServiceSpec{
		RunCheckpointStore:   checkpointStore,
		SupervisorService:    supervisorService,
		ArchiveBackend:       archiveBackend,
		SnapshotBackend:      snapshotBackend,
		RunStore:             runStore,
		SessionStore:         sessionStore,
		ComputeInstanceStore: computeInstanceStore,
		ComputeProviderStore: computeProviderStore,
		AtomicExecutor:       atomicExecutor,
	})

	runStreamService := services.NewRunStreamService(services.RunStreamServiceSpec{
		RunsService:    runService,
		InstancesStore: computeInstanceStore,
		Supervisor:     supervisorService,
	})
	mcpGatewayEndpointURL := ""
	if e.Config.GatewayEnabled {
		mcpGatewayEndpointURL = strings.TrimRight(e.Config.Bifrost.GatewayURL, "/") + "/mcp"
	}
	mcpAccessService := services.NewMCPAccessService(services.MCPAccessServiceSpec{
		AtomicExecutor:         atomicExecutor,
		RunsStore:              runStore,
		SessionsStore:          sessionStore,
		AgentVersionsStore:     agentVersionStore,
		ConnectionsStore:       mcpConnectionsStore,
		AuthorizationsStore:    mcpAuthorizationsStore,
		RunMCPCredentialsStore: runMCPCredentialsStore,
		OrganisationResolver:   organisationResolver,
		SecretService:          secretService,
		Gateway:                e.BifrostClient,
		GatewayEndpointURL:     mcpGatewayEndpointURL,
	})

	supervisorRunAssigner := services.NewSupervisorRunAssigner(services.SupervisorRunAssignerSpec{
		MaxArtifactsPerRun:       e.Config.MaxArtifactsPerRun,
		RunCheckpointService:     runCheckpointService,
		ComputeInstanceService:   computeInstanceService,
		FileService:              fileService,
		SkillBundleService:       skillBundleService,
		SessionsStore:            sessionStore,
		AgentVersionsStore:       agentVersionStore,
		EnvironmentVersionsStore: environmentVersionStore,
		ModelsStore:              modelStore,
		ProvidersStore:           providerStore,
		RunUsageStore:            runUsageStore,
		OrganisationResolver:     organisationResolver,
		SecretService:            secretService,
		ModelGateway:             modelGatewayService,
		MCPAccess:                mcpAccessService,
		Supervisor:               supervisorService,
		GatewayEnabled:           e.Config.GatewayEnabled,
		GatewayURL:               e.Config.Bifrost.GatewayURL,
	})

	e.Services = Services{
		MCPAccessService:                 mcpAccessService,
		MCPAuthorizationService:          mcpAuthorizationService,
		MCPConnectionService:             mcpConnectionService,
		SupervisorService:                supervisorService,
		SupervisorRunAssigner:            supervisorRunAssigner,
		ModelUsagePolicyService:          modelUsagePolicyService,
		ModelGatewayService:              modelGatewayService,
		RunUsageService:                  runUsageService,
		SkillBundleService:               skillBundleService,
		FileService:                      fileService,
		ArtifactService:                  artifactService,
		RunService:                       runService,
		RunCheckpointService:             runCheckpointService,
		RunStreamService:                 runStreamService,
		ComputeInstanceService:           computeInstanceService,
		ComputeProviderOperationsService: computeProviderOperationsService,
		ImagePreloadService:              imagePreloadService,
		EncryptionService:                encryption,
		SecretService:                    secretService,
		EnvironmentService:               environmentService,
		ModelProviderService:             modelProviderService,
		ConfiguredModelService:           configuredModelService,
		AgentService:                     agentService,
		SessionService:                   sessionService,
		ComputeProviderService:           computeProviderService,
		MembershipWriter:                 membershipWriter,
		AuthenticationService:            authenticationService,
		CLILoginService:                  cliLoginService,
		OrganisationService:              organisationService,
		ProjectService:                   projectService,
		OrganisationMemberService:        organisationMemberService,
		ProjectMemberService:             projectMemberService,
		UserService:                      userService,
		APITokenService:                  apiTokenService,
	}
}

func (e *environmentImpl) Shutdown(ctx context.Context) error {
	if e.WorkerManager != nil {
		e.WorkerManager.Stop()
	}
	if e.PolicyManager != nil {
		e.PolicyManager.Close()
	}
	if e.DBSession != nil {
		return e.DBSession.Close()
	}
	return nil
}
