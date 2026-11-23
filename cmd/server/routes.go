package server

import (
	"net/http"

	"github.com/Stackdome/Axernel-Strands/cmd/environment"
	"github.com/Stackdome/Axernel-Strands/internal/handlers"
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
	providers.HandleFunc("/{providerId}/credentials", providerHandler.RotateCredentials).Methods(http.MethodPut)

	authentication := apiRouter.PathPrefix("/auth").Subrouter()
	authentication.HandleFunc("/signup", authenticationHandler.Signup).Methods(http.MethodPost)
	authentication.HandleFunc("/login", authenticationHandler.Login).Methods(http.MethodPost)
	authentication.HandleFunc("/refresh", authenticationHandler.Refresh).Methods(http.MethodPost)
	authentication.HandleFunc("/logout", authenticationHandler.Logout).Methods(http.MethodPost)
	authentication.HandleFunc("/github", authenticationHandler.StartGitHubSignIn).Methods(http.MethodGet)
	authentication.HandleFunc("/github/callback", authenticationHandler.CompleteGitHubSignIn).Methods(http.MethodGet)

	currentUser := apiRouter.PathPrefix("/users/current").Subrouter()
	currentUser.HandleFunc("", userHandler.GetCurrent).Methods(http.MethodGet)
	currentUser.HandleFunc("/password", userHandler.ChangePassword).Methods(http.MethodPost)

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
	computeProviders.HandleFunc("/{providerId}", computeProviderHandler.Get).Methods(http.MethodGet)

	models := apiRouter.
		PathPrefix("/organisations/{orgId}/configured-models").
		Subrouter()

	models.HandleFunc("", modelHandler.Create).Methods(http.MethodPost)
	models.HandleFunc("", modelHandler.List).Methods(http.MethodGet)
	models.HandleFunc("/{modelId}", modelHandler.Get).Methods(http.MethodGet)

	agents := apiRouter.
		PathPrefix("/projects/{projectId}/agents").
		Subrouter()

	agents.HandleFunc("", agentHandler.Create).Methods(http.MethodPost)
	agents.HandleFunc("/{agentId}", agentHandler.Get).Methods(http.MethodGet)

	sessions := apiRouter.
		PathPrefix("/projects/{projectId}/sessions").
		Subrouter()

	sessions.HandleFunc("", sessionHandler.Create).Methods(http.MethodPost)
	sessions.HandleFunc("", sessionHandler.List).Methods(http.MethodGet)
	sessions.HandleFunc("/{sessionId}", sessionHandler.Get).Methods(http.MethodGet)

	runs := sessions.PathPrefix("/{sessionId}/runs").Subrouter()
	runs.HandleFunc("", runHandler.Create).Methods(http.MethodPost)
	runs.HandleFunc("", runHandler.List).Methods(http.MethodGet)
	runs.HandleFunc("/{runId}", runHandler.Get).Methods(http.MethodGet)
	runs.HandleFunc("/{runId}/cancel", runHandler.Cancel).Methods(http.MethodPost)
	runs.HandleFunc("/{runId}/events", runStreamHandler.Events).Methods(http.MethodGet)
	runs.HandleFunc("/{runId}/audit", runStreamHandler.Audit).Methods(http.MethodGet)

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

	return router
}
