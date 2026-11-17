package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
)

type SSLMode string

const (
	DBSSLModeDisable SSLMode = "disable"
	DBSSLModeRequire SSLMode = "require"
)

type DatabaseConfig struct {
	Host               string
	Port               int
	Name               string
	Username           string
	Password           string
	SSLMode            SSLMode
	RootCertFile       string
	MaxOpenConnections int
	MaxIdleConnections int
}

func NewDatabaseConfig() *DatabaseConfig {
	return &DatabaseConfig{}
}

func (c *DatabaseConfig) LoadEnvVariables() {
	if value, found := EnvDBHost.Lookup(); found {
		c.Host = value
	}
	if value, found := EnvDBPort.Lookup(); found {
		c.Port = value
	}
	if value, found := EnvDBName.Lookup(); found {
		c.Name = value
	}
	if value, found := EnvDBUsername.Lookup(); found {
		c.Username = value
	}
	if value, found := EnvDBPassword.Lookup(); found {
		c.Password = value
	}
	if value, found := EnvDBSSLMode.Lookup(); found {
		c.SSLMode = SSLMode(value)
	}
	if value, found := EnvDBMaxConnections.Lookup(); found {
		c.MaxOpenConnections = value
	}
	if value, found := EnvDBMaxIdleConnections.Lookup(); found {
		c.MaxIdleConnections = value
	}
	if value, found := EnvDBRootCertFile.Lookup(); found {
		c.RootCertFile = value
	}
}

func (c *DatabaseConfig) Validate() error {
	switch {
	case c.Host == "":
		return fmt.Errorf("database host is required")
	case c.Port < 1 || c.Port > 65535:
		return fmt.Errorf("database port must be between 1 and 65535")
	case c.Name == "":
		return fmt.Errorf("database name is required")
	case c.Username == "":
		return fmt.Errorf("database username is required")
	case c.Password == "":
		return fmt.Errorf("database password is required")
	case c.SSLMode != DBSSLModeDisable && c.SSLMode != DBSSLModeRequire:
		return fmt.Errorf("database SSL mode must be disable or require")
	case c.MaxOpenConnections < 0:
		return fmt.Errorf("maximum open database connections cannot be negative")
	case c.MaxIdleConnections < 0:
		return fmt.Errorf("maximum idle database connections cannot be negative")
	default:
		return nil
	}
}

func (c DatabaseConfig) ConnectionString() string {
	options := url.Values{}
	options.Set("timezone", "UTC")
	options.Set("sslmode", string(c.SSLMode))
	if c.RootCertFile != "" {
		options.Set("sslrootcert", c.RootCertFile)
	}

	connection := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.Username, c.Password),
		Host:     net.JoinHostPort(c.Host, strconv.Itoa(c.Port)),
		Path:     "/" + c.Name,
		RawQuery: options.Encode(),
	}
	return connection.String()
}
