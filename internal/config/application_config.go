package config

import "fmt"

type ApplicationConfig struct {
	Server        *ServerConfig
	Database      *DatabaseConfig
	EncryptionKey string
	LogLevel      string
	LogFormat     string
}

func NewApplicationConfig() *ApplicationConfig {
	return &ApplicationConfig{
		Server:   NewServerConfig(),
		Database: NewDatabaseConfig(),
	}
}

func (c *ApplicationConfig) LoadEnvVariables() error {
	c.Server.LoadEnvVariables()
	c.Database.LoadEnvVariables()

	if value, found := EnvEncryptionKey.Lookup(); found {
		c.EncryptionKey = value
	}
	if value, found := EnvLogLevel.Lookup(); found {
		c.LogLevel = value
	}
	if value, found := EnvLogFormat.Lookup(); found {
		c.LogFormat = value
	}
	return nil
}

func (c *ApplicationConfig) Validate() error {
	if err := c.Server.Validate(); err != nil {
		return err
	}
	if err := c.Database.Validate(); err != nil {
		return err
	}
	if c.EncryptionKey == "" {
		return fmt.Errorf("encryption key is required")
	}
	return nil
}
