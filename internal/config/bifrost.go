package config

import (
	"fmt"
	"net/url"
)

type BifrostConfig struct {
	AdminURL      string
	GatewayURL    string
	AdminUsername string
	AdminPassword string
}

func NewBifrostConfig() *BifrostConfig {
	return &BifrostConfig{}
}

func (c *BifrostConfig) LoadEnvVariables() {
	if value, found := EnvBifrostAdminURL.Lookup(); found {
		c.AdminURL = value
	}
	if value, found := EnvBifrostGatewayURL.Lookup(); found {
		c.GatewayURL = value
	}
	if value, found := EnvBifrostAdminUsername.Lookup(); found {
		c.AdminUsername = value
	}
	if value, found := EnvBifrostAdminPassword.Lookup(); found {
		c.AdminPassword = value
	}
}

func (c *BifrostConfig) Validate() error {
	if err := validateBifrostURL("admin URL", c.AdminURL); err != nil {
		return err
	}
	if err := validateBifrostURL("gateway URL", c.GatewayURL); err != nil {
		return err
	}
	if c.AdminUsername == "" {
		return fmt.Errorf("bifrost admin username is required")
	}
	if c.AdminPassword == "" {
		return fmt.Errorf("bifrost admin password is required")
	}
	return nil
}

func validateBifrostURL(name string, value string) error {
	if value == "" {
		return fmt.Errorf("bifrost %s is required", name)
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("bifrost %s must be a valid HTTP or HTTPS URL", name)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return fmt.Errorf("bifrost %s must be an absolute HTTP or HTTPS URL", name)
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return fmt.Errorf("bifrost %s must not contain credentials, query parameters, or a fragment", name)
	}
	return nil
}
