package environment

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/auth/casbin"
	"github.com/Stackdome/Axernel-Strands/internal/config"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/gateway/bifrost"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	runworker "github.com/Stackdome/Axernel-Strands/internal/worker/run"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/pkg/storage"
	"github.com/Stackdome/Axernel-Strands/pkg/worker/workermanager"
)

type EnvImpl interface {
	Init(ctx context.Context) error
	InitDatabase(ctx context.Context) error
	InitPolicies(ctx context.Context) error
	Environment() *Env
	Shutdown(ctx context.Context) error
}

type Env struct {
	BifrostClient         *bifrost.Client
	StorageBackend        storage.StorageBackend
	Name                  string
	Config                *config.ApplicationConfig
	DBSession             *db.Session
	PolicyManager         *casbin.Manager
	Services              Services
	APITokenAuthenticator auth.APITokenAuthenticator
	Logger                logger.Logger
	WorkerManager         *workermanager.WorkerManager
}

type Services struct {
	SkillBundleService               services.SkillBundleService
	FileService                      services.FileService
	MCPAccessService                 services.MCPAccessService
	MCPAuthorizationService          services.MCPAuthorizationService
	MCPConnectionService             services.MCPConnectionService
	SupervisorService                services.SupervisorService
	SupervisorRunAssigner            runworker.SupervisorRunAssigner
	ModelUsagePolicyService          services.ModelUsagePolicyService
	ModelGatewayService              services.ModelGatewayService
	RunUsageService                  services.RunUsageService
	ArtifactService                  services.ArtifactService
	RunService                       services.RunService
	RunStreamService                 services.RunStreamService
	ComputeInstanceService           services.ComputeInstanceService
	ComputeProviderOperationsService services.ComputeProviderOperationsService
	ImagePreloadService              services.ImagePreloadService
	EncryptionService                services.EncryptionService
	SecretService                    services.SecretService
	ModelProviderService             services.ModelProviderService
	ConfiguredModelService           services.ConfiguredModelService
	EnvironmentService               services.EnvironmentService
	AgentService                     services.AgentService
	SessionService                   services.SessionService
	ComputeProviderService           services.ComputeProviderService
	MembershipWriter                 services.MembershipWriter
	AuthenticationService            services.AuthenticationService
	CLILoginService                  services.CLILoginService
	OrganisationService              services.OrganisationService
	ProjectService                   services.ProjectService
	OrganisationMemberService        services.OrganisationMemberService
	ProjectMemberService             services.ProjectMemberService
	UserService                      services.UserService
	APITokenService                  services.APITokenService
}
