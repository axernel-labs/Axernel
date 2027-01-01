package config

import (
	"fmt"
	"math"
	"time"
)

const minJWTSecretBytes = 32

type ApplicationConfig struct {
	MaxArtifactsPerRun               int32
	MaxFileSizeBytes                 int64
	GatewayEnabled                   bool
	SignupDisabled                   bool
	ModelProviderAllowPrivateNetwork bool
	Bifrost                          *BifrostConfig
	GitHubSignIn                     *GitHubSignInConfig
	Storage                          *StorageConfig
	Server                           *ServerConfig
	Database                         *DatabaseConfig
	EncryptionKey                    string
	JWTSecret                        string
	LogLevel                         string
	LogFormat                        string
	PolicyRefreshInterval            time.Duration
	PlatformEnvironmentsFile         *string
	PlatformComputeProvidersFile     *string
	PlatformModelsFile               *string
}

func NewApplicationConfig() *ApplicationConfig {
	return &ApplicationConfig{
		Bifrost:      NewBifrostConfig(),
		GitHubSignIn: NewGitHubSignInConfig(),
		Server:       NewServerConfig(),
		Storage:      NewStorageConfig(),
		Database:     NewDatabaseConfig(),
	}
}

func (c *ApplicationConfig) LoadEnvVariables() error {
	if value, found := EnvMaxArtifactsPerRun.Lookup(); found {
		if value < 1 || value > math.MaxInt32 {
			return fmt.Errorf("MAX_ARTIFACTS_PER_RUN must be between 1 and %d", math.MaxInt32)
		}
		c.MaxArtifactsPerRun = int32(value)
	}

	if value, found := EnvMaxFileSizeBytes.Lookup(); found {
		c.MaxFileSizeBytes = int64(value)
	}

	if value, found := EnvGatewayEnabled.Lookup(); found {
		c.GatewayEnabled = value
	}
	if value, found := EnvSignupDisabled.Lookup(); found {
		c.SignupDisabled = value
	}
	if value, found := EnvModelProviderAllowPrivateNetwork.Lookup(); found {
		c.ModelProviderAllowPrivateNetwork = value
	}

	c.Bifrost.LoadEnvVariables()
	c.GitHubSignIn.LoadEnvVariables()
	c.Server.LoadEnvVariables()
	c.Database.LoadEnvVariables()
	c.Storage.LoadEnvVariables()

	if value, found := EnvEncryptionKey.Lookup(); found {
		c.EncryptionKey = value
	}
	if value, found := EnvJWTSecret.Lookup(); found {
		c.JWTSecret = value
	}
	if value, found := EnvLogLevel.Lookup(); found {
		c.LogLevel = value
	}
	if value, found := EnvLogFormat.Lookup(); found {
		c.LogFormat = value
	}
	if value, found := EnvPolicyRefreshIntervalSeconds.Lookup(); found {
		c.PolicyRefreshInterval = time.Duration(value) * time.Second
	}
	if path, found := EnvPlatformEnvironmentsFile.Lookup(); found && path != "" {
		c.PlatformEnvironmentsFile = &path
	}
	if path, found := EnvPlatformComputeProvidersFile.Lookup(); found && path != "" {
		c.PlatformComputeProvidersFile = &path
	}
	if path, found := EnvPlatformModelsFile.Lookup(); found && path != "" {
		c.PlatformModelsFile = &path
	}
	return nil
}

func (c *ApplicationConfig) Validate() error {
	if c.MaxArtifactsPerRun <= 0 {
		return fmt.Errorf("maximum artifacts per run must be positive")
	}

	if c.MaxFileSizeBytes <= 0 {
		return fmt.Errorf("maximum file size must be positive")
	}

	if c.GatewayEnabled {
		if err := c.Bifrost.Validate(); err != nil {
			return err
		}
	}
	if c.GitHubSignIn.Enabled() {
		if err := c.GitHubSignIn.Validate(); err != nil {
			return err
		}
	}
	if err := c.Server.Validate(); err != nil {
		return err
	}
	if err := c.Database.Validate(); err != nil {
		return err
	}
	if err := c.Storage.Validate(); err != nil {
		return err
	}
	if c.EncryptionKey == "" {
		return fmt.Errorf("encryption key is required")
	}
	if len(c.JWTSecret) < minJWTSecretBytes {
		return fmt.Errorf("JWT secret must be at least %d bytes", minJWTSecretBytes)
	}
	if c.PolicyRefreshInterval <= 0 {
		return fmt.Errorf("policy refresh interval must be positive")
	}
	return nil
}
