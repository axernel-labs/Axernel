package server

import (
	"net/http"
	"strings"

	"github.com/axernel-labs/axernel/cmd/environment"
	"github.com/axernel-labs/axernel/internal/handlers"
	"github.com/axernel-labs/axernel/pkg/web"
	"github.com/gorilla/mux"
)

const fileUploadRequestOverheadBytes = 1 << 20

func newRouter(env *environment.Env) *mux.Router {
	router := mux.NewRouter()
	apiRouter := router.PathPrefix("/api/v1").Subrouter()

	mcpConnectionHandler := handlers.NewMCPConnectionHandler(
		handlers.MCPConnectionHandlerSpec{
			MCPConnectionService: env.Services.MCPConnectionService,
			Logger:               env.Logger,
		},
	)

	mcpAuthorizationHandler := handlers.NewMCPAuthorizationHandler(
		handlers.MCPAuthorizationHandlerSpec{
			MCPAuthorizationService: env.Services.MCPAuthorizationService,
			Logger:                  env.Logger,
		},
	)

	providerHandler := handlers.NewModelProviderHandler(
		handlers.ModelProviderHandlerSpec{
			ModelProviderService: env.Services.ModelProviderService,
			Logger:               env.Logger,
		},
	)

	modelHandler := handlers.NewConfiguredModelHandler(
		handlers.ConfiguredModelHandlerSpec{
			ConfiguredModelService: env.Services.ConfiguredModelService,
			Logger:                 env.Logger,
		},
	)

	environmentHandler := handlers.NewEnvironmentHandler(handlers.EnvironmentHandlerSpec{
		EnvironmentService: env.Services.EnvironmentService,
		Logger:             env.Logger,
	})
	secretHandler := handlers.NewSecretHandler(handlers.SecretHandlerSpec{
		SecretService: env.Services.SecretService,
		Logger:        env.Logger,
	})
	agentHandler := handlers.NewAgentHandler(handlers.AgentHandlerSpec{
		AgentService: env.Services.AgentService,
		Logger:       env.Logger,
	})

	sessionHandler := handlers.NewSessionHandler(handlers.SessionHandlerSpec{
		SessionService: env.Services.SessionService,
		Logger:         env.Logger,
	})

	runHandler := handlers.NewRunHandler(handlers.RunHandlerSpec{
		RunService: env.Services.RunService,
		Logger:     env.Logger,
	})

	authenticationHandler := handlers.NewAuthenticationHandler(handlers.AuthenticationHandlerSpec{
		AuthenticationService: env.Services.AuthenticationService,
		SecureCookies:         env.Name != environment.DevelopmentEnvironment,
		Logger:                env.Logger,
	})
	cliLoginHandler := handlers.NewCLILoginHandler(handlers.CLILoginHandlerSpec{
		CLILoginService: env.Services.CLILoginService,
		Logger:          env.Logger,
	})

	configHandler := handlers.NewConfigHandler(handlers.ConfigHandlerSpec{
		GitHubSignInEnabled: env.Config.GitHubSignIn.Enabled(),
		SignupEnabled:       !env.Config.SignupDisabled,
		Logger:              env.Logger,
	})

	organisationHandler := handlers.NewOrganisationHandler(handlers.OrganisationHandlerSpec{
		OrganisationService: env.Services.OrganisationService,
		Logger:              env.Logger,
	})

	projectHandler := handlers.NewProjectHandler(handlers.ProjectHandlerSpec{
		ProjectService: env.Services.ProjectService,
		Logger:         env.Logger,
	})

	organisationMemberHandler := handlers.NewOrganisationMemberHandler(handlers.OrganisationMemberHandlerSpec{
		OrganisationMemberService: env.Services.OrganisationMemberService,
		Logger:                    env.Logger,
	})

	projectMemberHandler := handlers.NewProjectMemberHandler(handlers.ProjectMemberHandlerSpec{
		ProjectMemberService: env.Services.ProjectMemberService,
		Logger:               env.Logger,
	})

	userHandler := handlers.NewUserHandler(handlers.UserHandlerSpec{
		UserService:   env.Services.UserService,
		SecureCookies: env.Name != environment.DevelopmentEnvironment,
		Logger:        env.Logger,
	})

	runStreamHandler := handlers.NewRunStreamHandler(handlers.RunStreamHandlerSpec{
		RunStreamService: env.Services.RunStreamService,
		Logger:           env.Logger,
	})

	fileHandler := handlers.NewFileHandler(handlers.FileHandlerSpec{
		FileService:     env.Services.FileService,
		MaxRequestBytes: env.Config.MaxFileSizeBytes + fileUploadRequestOverheadBytes,
		Logger:          env.Logger,
	})

	skillBundleHandler := handlers.NewSkillBundleHandler(handlers.SkillBundleHandlerSpec{
		SkillBundleService: env.Services.SkillBundleService,
		Logger:             env.Logger,
	})

	artifactHandler := handlers.NewArtifactHandler(handlers.ArtifactHandlerSpec{
		ArtifactService: env.Services.ArtifactService,
		Logger:          env.Logger,
	})

	apiTokenHandler := handlers.NewAPITokenHandler(handlers.APITokenHandlerSpec{
		APITokenService: env.Services.APITokenService,
		Logger:          env.Logger,
	})

	computeProviderHandler := handlers.NewComputeProviderHandler(handlers.ComputeProviderHandlerSpec{
		ComputeProviderService: env.Services.ComputeProviderService,
		Logger:                 env.Logger,
	})

	providers := apiRouter.
		PathPrefix("/organisations/{orgId}/model-providers").
		Subrouter()

	providers.HandleFunc("", providerHandler.Create).Methods(http.MethodPost)
	providers.HandleFunc("", providerHandler.List).Methods(http.MethodGet)
	providers.HandleFunc("/{providerId}", providerHandler.Get).Methods(http.MethodGet)
	providers.HandleFunc("/{providerId}", providerHandler.Rename).Methods(http.MethodPut)
	providers.HandleFunc("/{providerId}", providerHandler.Retire).Methods(http.MethodDelete)
	providers.HandleFunc("/{providerId}/credentials", providerHandler.RotateCredentials).Methods(http.MethodPut)

	apiRouter.HandleFunc("/config", configHandler.Get).Methods(http.MethodGet)

	authentication := apiRouter.PathPrefix("/auth").Subrouter()
	authentication.HandleFunc("/signup", authenticationHandler.Signup).Methods(http.MethodPost)
	authentication.HandleFunc("/login", authenticationHandler.Login).Methods(http.MethodPost)
	authentication.HandleFunc("/refresh", authenticationHandler.Refresh).Methods(http.MethodPost)
	authentication.HandleFunc("/logout", authenticationHandler.Logout).Methods(http.MethodPost)
	authentication.HandleFunc("/github", authenticationHandler.StartGitHubSignIn).Methods(http.MethodGet)
	authentication.HandleFunc("/github/callback", authenticationHandler.CompleteGitHubSignIn).Methods(http.MethodGet)
	authentication.HandleFunc("/cli/start", cliLoginHandler.Start).Methods(http.MethodPost)
	authentication.HandleFunc("/cli/exchange", cliLoginHandler.Collect).Methods(http.MethodPost)

	currentUser := apiRouter.PathPrefix("/users/current").Subrouter()
	currentUser.HandleFunc("", userHandler.GetCurrent).Methods(http.MethodGet)
	currentUser.HandleFunc("/password", userHandler.ChangePassword).Methods(http.MethodPost)
	currentUser.HandleFunc("/cli-logins/approve", cliLoginHandler.Approve).Methods(http.MethodPost)
	currentUser.HandleFunc("/cli-logins/decline", cliLoginHandler.Decline).Methods(http.MethodPost)
	currentUser.HandleFunc("/organisations", organisationHandler.ListCurrentUserOrganisations).Methods(http.MethodGet)

	apiRouter.HandleFunc("/api-token-grants", apiTokenHandler.ListGrantable).Methods(http.MethodGet)

	currentUserAPITokens := currentUser.PathPrefix("/organisations/{orgId}/api-tokens").Subrouter()
	currentUserAPITokens.HandleFunc("", apiTokenHandler.Create).Methods(http.MethodPost)
	currentUserAPITokens.HandleFunc("", apiTokenHandler.List).Methods(http.MethodGet)
	currentUserAPITokens.HandleFunc("/{tokenId}", apiTokenHandler.Revoke).Methods(http.MethodDelete)

	apiRouter.HandleFunc("/organisations/{orgId}", organisationHandler.Get).Methods(http.MethodGet)

	organisationProjects := apiRouter.PathPrefix("/organisations/{orgId}/projects").Subrouter()
	organisationProjects.HandleFunc("", projectHandler.List).Methods(http.MethodGet)
	organisationProjects.HandleFunc("", projectHandler.Create).Methods(http.MethodPost)

	organisationMembers := apiRouter.PathPrefix("/organisations/{orgId}/members").Subrouter()
	organisationMembers.HandleFunc("", organisationMemberHandler.List).Methods(http.MethodGet)
	organisationMembers.HandleFunc("", organisationMemberHandler.Add).Methods(http.MethodPost)
	organisationMembers.HandleFunc("/{userId}", organisationMemberHandler.ChangeRole).Methods(http.MethodPut)
	organisationMembers.HandleFunc("/{userId}", organisationMemberHandler.Remove).Methods(http.MethodDelete)

	apiRouter.HandleFunc("/projects/{projectId}", projectHandler.Get).Methods(http.MethodGet)
	apiRouter.HandleFunc("/projects/{projectId}/usage", projectHandler.GetUsage).Methods(http.MethodGet)
	apiRouter.HandleFunc("/projects/{projectId}", projectHandler.Update).Methods(http.MethodPut)

	projectMembers := apiRouter.PathPrefix("/projects/{projectId}/members").Subrouter()
	projectMembers.HandleFunc("", projectMemberHandler.List).Methods(http.MethodGet)
	projectMembers.HandleFunc("", projectMemberHandler.Add).Methods(http.MethodPost)
	projectMembers.HandleFunc("/{userId}", projectMemberHandler.ChangeRole).Methods(http.MethodPut)
	projectMembers.HandleFunc("/{userId}", projectMemberHandler.Remove).Methods(http.MethodDelete)

	mcpConnections := apiRouter.
		PathPrefix("/organisations/{orgId}/mcp-connections").
		Subrouter()

	mcpConnections.HandleFunc("", mcpConnectionHandler.Create).Methods(http.MethodPost)
	mcpConnections.HandleFunc("", mcpConnectionHandler.List).Methods(http.MethodGet)
	mcpConnections.HandleFunc("/{connectionId}", mcpConnectionHandler.Get).Methods(http.MethodGet)

	projectMCPConnections := apiRouter.
		PathPrefix("/projects/{projectId}/mcp-connections/{connectionId}").
		Subrouter()

	projectMCPConnections.HandleFunc("/authorizations", mcpAuthorizationHandler.Create).Methods(http.MethodPost)
	projectMCPConnections.HandleFunc("/authorizations", mcpAuthorizationHandler.List).Methods(http.MethodGet)
	projectMCPConnections.HandleFunc("/discover-tools", mcpConnectionHandler.DiscoverTools).Methods(http.MethodPost)

	mcpAuthorizations := apiRouter.
		PathPrefix("/projects/{projectId}/mcp-authorizations").
		Subrouter()

	mcpAuthorizations.HandleFunc("/{authorizationId}", mcpAuthorizationHandler.Get).Methods(http.MethodGet)
	mcpAuthorizations.HandleFunc("/{authorizationId}", mcpAuthorizationHandler.Delete).Methods(http.MethodDelete)
	mcpAuthorizations.HandleFunc("/{authorizationId}", mcpAuthorizationHandler.ReplaceHeaders).Methods(http.MethodPut)
	mcpAuthorizations.HandleFunc("/{authorizationId}/connect", mcpAuthorizationHandler.Connect).Methods(http.MethodPost)
	mcpAuthorizations.HandleFunc("/{authorizationId}/verify", mcpAuthorizationHandler.Verify).Methods(http.MethodPost)

	computeProviders := apiRouter.
		PathPrefix("/organisations/{orgId}/compute-providers").
		Subrouter()

	computeProviders.HandleFunc("", computeProviderHandler.Create).Methods(http.MethodPost)
	computeProviders.HandleFunc("", computeProviderHandler.List).Methods(http.MethodGet)
	computeProviders.HandleFunc("/{providerId}", computeProviderHandler.Get).Methods(http.MethodGet)
	computeProviders.HandleFunc("/{providerId}", computeProviderHandler.Rename).Methods(http.MethodPut)
	computeProviders.HandleFunc("/{providerId}/credentials", computeProviderHandler.RotateCredentials).Methods(http.MethodPut)

	models := apiRouter.
		PathPrefix("/organisations/{orgId}/configured-models").
		Subrouter()

	models.HandleFunc("", modelHandler.Create).Methods(http.MethodPost)
	models.HandleFunc("", modelHandler.List).Methods(http.MethodGet)
	models.HandleFunc("/{modelId}", modelHandler.Get).Methods(http.MethodGet)
	models.HandleFunc("/{modelId}", modelHandler.Retire).Methods(http.MethodDelete)
	models.HandleFunc("/{modelId}/pricing", modelHandler.UpdatePricing).Methods(http.MethodPut)

	environments := apiRouter.
		PathPrefix("/projects/{projectId}/environments").
		Subrouter()

	environments.HandleFunc("", environmentHandler.Create).Methods(http.MethodPost)
	environments.HandleFunc("", environmentHandler.List).Methods(http.MethodGet)
	environments.HandleFunc("/{environmentId}", environmentHandler.Get).Methods(http.MethodGet)
	environments.HandleFunc("/{environmentId}", environmentHandler.Update).Methods(http.MethodPut)
	environments.HandleFunc("/{environmentId}/versions", environmentHandler.ListVersions).Methods(http.MethodGet)
	environments.HandleFunc("/{environmentId}/versions/{versionId}", environmentHandler.GetVersion).Methods(http.MethodGet)

	secrets := apiRouter.
		PathPrefix("/projects/{projectId}/secrets").
		Subrouter()

	secrets.HandleFunc("", secretHandler.Create).Methods(http.MethodPost)
	secrets.HandleFunc("", secretHandler.List).Methods(http.MethodGet)
	secrets.HandleFunc("/{secretId}", secretHandler.Get).Methods(http.MethodGet)
	secrets.HandleFunc("/{secretId}", secretHandler.Update).Methods(http.MethodPut)
	secrets.HandleFunc("/{secretId}", secretHandler.Delete).Methods(http.MethodDelete)
	secrets.HandleFunc("/{secretId}/versions", secretHandler.ListVersions).Methods(http.MethodGet)
	secrets.HandleFunc("/{secretId}/versions/{versionId}", secretHandler.GetVersion).Methods(http.MethodGet)

	agents := apiRouter.
		PathPrefix("/projects/{projectId}/agents").
		Subrouter()

	agents.HandleFunc("", agentHandler.Create).Methods(http.MethodPost)
	agents.HandleFunc("", agentHandler.List).Methods(http.MethodGet)
	agents.HandleFunc("/{agentId}", agentHandler.Get).Methods(http.MethodGet)
	agents.HandleFunc("/{agentId}", agentHandler.Update).Methods(http.MethodPut)
	agents.HandleFunc("/{agentId}/versions", agentHandler.ListVersions).Methods(http.MethodGet)
	agents.HandleFunc("/{agentId}/versions/{versionId}", agentHandler.GetVersion).Methods(http.MethodGet)

	sessions := apiRouter.
		PathPrefix("/projects/{projectId}/sessions").
		Subrouter()

	sessions.HandleFunc("", sessionHandler.Create).Methods(http.MethodPost)
	sessions.HandleFunc("", sessionHandler.List).Methods(http.MethodGet)
	sessions.HandleFunc("/{sessionId}", sessionHandler.Get).Methods(http.MethodGet)
	sessions.HandleFunc("/{sessionId}/usage", sessionHandler.GetUsage).Methods(http.MethodGet)
	sessions.HandleFunc("/{sessionId}/close", sessionHandler.Close).Methods(http.MethodPost)

	runs := sessions.PathPrefix("/{sessionId}/runs").Subrouter()
	runs.HandleFunc("", runHandler.Create).Methods(http.MethodPost)
	runs.HandleFunc("", runHandler.List).Methods(http.MethodGet)
	runs.HandleFunc("/{runId}", runHandler.Get).Methods(http.MethodGet)
	runs.HandleFunc("/{runId}/cancel", runHandler.Cancel).Methods(http.MethodPost)
	runs.HandleFunc("/{runId}/events", runStreamHandler.Events).Methods(http.MethodGet)
	runs.HandleFunc("/{runId}/audit", runStreamHandler.Audit).Methods(http.MethodGet)
	runs.HandleFunc("/{runId}/artifacts.zip", artifactHandler.DownloadRunArchive).Methods(http.MethodGet)

	artifacts := apiRouter.
		PathPrefix("/projects/{projectId}/artifacts").
		Subrouter()

	artifacts.HandleFunc("/{artifactId}", artifactHandler.Get).Methods(http.MethodGet)
	artifacts.HandleFunc("/{artifactId}/content", artifactHandler.Download).Methods(http.MethodGet)

	skillBundles := apiRouter.PathPrefix("/organisations/{orgId}/skill-bundles").Subrouter()
	skillBundles.HandleFunc("", skillBundleHandler.Create).Methods(http.MethodPost)
	skillBundles.HandleFunc("", skillBundleHandler.List).Methods(http.MethodGet)
	skillBundles.HandleFunc("/{bundleId}", skillBundleHandler.Get).Methods(http.MethodGet)
	skillBundles.HandleFunc("/{bundleId}", skillBundleHandler.Update).Methods(http.MethodPost)
	skillBundles.HandleFunc("/{bundleId}/versions", skillBundleHandler.ListVersions).Methods(http.MethodGet)

	organisationFiles := apiRouter.PathPrefix("/organisations/{orgId}/files").Subrouter()
	organisationFiles.HandleFunc("", fileHandler.Upload).Methods(http.MethodPost)
	organisationFiles.HandleFunc("", fileHandler.List).Methods(http.MethodGet)
	organisationFiles.HandleFunc("/{fileId}", fileHandler.Get).Methods(http.MethodGet)
	organisationFiles.HandleFunc("/{fileId}/content", fileHandler.Download).Methods(http.MethodGet)

	projectFiles := apiRouter.PathPrefix("/projects/{projectId}/files").Subrouter()
	projectFiles.HandleFunc("", fileHandler.Upload).Methods(http.MethodPost)
	projectFiles.HandleFunc("", fileHandler.List).Methods(http.MethodGet)
	projectFiles.HandleFunc("/{fileId}", fileHandler.Get).Methods(http.MethodGet)
	projectFiles.HandleFunc("/{fileId}/content", fileHandler.Download).Methods(http.MethodGet)

	healthHandler := handlers.NewHealthHandler(handlers.HealthHandlerSpec{
		Database: env.DBSession,
		Logger:   env.Logger,
	})
	router.HandleFunc("/healthz", healthHandler.Live).Methods(http.MethodGet)
	router.HandleFunc("/readyz", healthHandler.Ready).Methods(http.MethodGet)
	router.HandleFunc("/api/oauth/client-metadata.json", mcpAuthorizationHandler.GetClientMetadata).Methods(http.MethodGet)
	router.HandleFunc("/api/oauth/callback", mcpAuthorizationHandler.ForwardOAuthCallback).Methods(http.MethodGet)
	registerWebConsole(router)

	return router
}

func registerWebConsole(router *mux.Router) {
	router.PathPrefix("/").
		Methods(http.MethodGet, http.MethodHead).
		MatcherFunc(func(r *http.Request, _ *mux.RouteMatch) bool { return servesWebConsole(r.URL.Path) }).
		Handler(web.Handler())
}

func servesWebConsole(path string) bool {
	return !isAPIPath(path) && path != "/healthz" && path != "/readyz"
}

func isAPIPath(path string) bool {
	return path == "/api" || strings.HasPrefix(path, "/api/")
}
