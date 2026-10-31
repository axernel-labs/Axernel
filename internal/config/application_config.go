package config

import (
	"fmt"
	"time"
)

type ApplicationConfig struct {
	AIGatewayEnabled             bool
	Bifrost                      *BifrostConfig
	Storage                      *StorageConfig
	Server                       *ServerConfig
	Database                     *DatabaseConfig
	EncryptionKey                string
	LogLevel                     string
	LogFormat                    string
	PolicyRefreshInterval        time.Duration
	PlatformEnvironmentsFile     *string
	PlatformComputeProvidersFile *string
	PlatformModelsFile           *string
}

func NewApplicationConfig() *ApplicationConfig {
	return &ApplicationConfig{
		Bifrost:  NewBifrostConfig(),
		Server:   NewServerConfig(),
		Storage:  NewStorageConfig(),
		Database: NewDatabaseConfig(),
	}
}

func (c *ApplicationConfig) LoadEnvVariables() error {
	if value, found := EnvAIGatewayEnabled.Lookup(); found {
		c.AIGatewayEnabled = value
	}

	c.Bifrost.LoadEnvVariables()
	c.Server.LoadEnvVariables()
	c.Database.LoadEnvVariables()
	c.Storage.LoadEnvVariables()

	if value, found := EnvEncryptionKey.Lookup(); found {
		c.EncryptionKey = value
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
	if c.AIGatewayEnabled {
		if err := c.Bifrost.Validate(); err != nil {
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
	if c.PolicyRefreshInterval <= 0 {
		return fmt.Errorf("policy refresh interval must be positive")
	}
	return nil
}
