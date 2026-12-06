package config

import (
	"fmt"
	"net/url"
)

type GitHubSignInConfig struct {
	ClientID     string
	ClientSecret string
	CallbackURL  string
	WebURL       string
	APIURL       string
}

func NewGitHubSignInConfig() *GitHubSignInConfig {
	return &GitHubSignInConfig{}
}

func (c *GitHubSignInConfig) LoadEnvVariables() {
	if value, found := EnvGitHubClientID.Lookup(); found {
		c.ClientID = value
	}
	if value, found := EnvGitHubClientSecret.Lookup(); found {
		c.ClientSecret = value
	}
	if value, found := EnvGitHubCallbackURL.Lookup(); found {
		c.CallbackURL = value
	}
	if value, found := EnvGitHubURL.Lookup(); found {
		c.WebURL = value
	}
	if value, found := EnvGitHubAPIURL.Lookup(); found {
		c.APIURL = value
	}
}

func (c *GitHubSignInConfig) Requested() bool {
	return c.ClientID != "" || c.ClientSecret != "" || c.CallbackURL != ""
}

func (c *GitHubSignInConfig) Validate() error {
	switch {
	case c.ClientID == "":
		return fmt.Errorf("GITHUB_CLIENT_ID is required for GitHub sign-in")
	case c.ClientSecret == "":
		return fmt.Errorf("GITHUB_CLIENT_SECRET is required for GitHub sign-in")
	}
	for name, value := range map[string]string{
		"GITHUB_CALLBACK_URL": c.CallbackURL,
		"GITHUB_URL":          c.WebURL,
		"GITHUB_API_URL":      c.APIURL,
	} {
		if !isAbsoluteHTTPURL(value) {
			return fmt.Errorf("%s must be an absolute HTTP or HTTPS URL", name)
		}
	}
	return nil
}

func isAbsoluteHTTPURL(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
