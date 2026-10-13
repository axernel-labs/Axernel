package config

import "fmt"

type ServerConfig struct {
	BindAddress string
}

func NewServerConfig() *ServerConfig {
	return &ServerConfig{}
}

func (c *ServerConfig) LoadEnvVariables() {
	if value, found := EnvServerBindAddress.Lookup(); found {
		c.BindAddress = value
	}
}

func (c *ServerConfig) Validate() error {
	if c.BindAddress == "" {
		return fmt.Errorf("server bind address is required")
	}
	return nil
}
