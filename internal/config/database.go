package config

import (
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

func (c DatabaseConfig) ConnectionString() string {
	options := url.Values{}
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
