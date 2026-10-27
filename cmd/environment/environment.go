package environment

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/config"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

type EnvImpl interface {
	Init(ctx context.Context) error
	InitDatabase(ctx context.Context) error
	Environment() *Env
	Shutdown(ctx context.Context) error
}

type Env struct {
	Name          string
	Config        *config.ApplicationConfig
	DBSession     *db.Session
	PolicyManager auth.PolicyManager
	Services      Services
	Logger        logger.Logger
}

type Services struct {
	EncryptionService      services.EncryptionService
	SecretService          services.SecretService
	ModelProviderService   services.ModelProviderService
	ConfiguredModelService services.ConfiguredModelService
	EnvironmentService     services.EnvironmentService
	AgentService           services.AgentService
	SessionService         services.SessionService
	ComputeProviderService services.ComputeProviderService
}
