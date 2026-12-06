package github

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	gogithub "github.com/google/go-github/v84/github"
	"golang.org/x/oauth2"
)

var signInScopes = []string{"read:user", "user:email"}

type User struct {
	ID                   int64
	Login                string
	Name                 string
	VerifiedPrimaryEmail string
}

type OAuthClientSpec struct {
	ClientID     string
	ClientSecret string
	CallbackURL  string
	WebURL       string
	APIURL       string
	HTTPClient   *http.Client
}

type OAuthClient struct {
	config     oauth2.Config
	apiURL     string
	httpClient *http.Client
}

func NewOAuthClient(spec OAuthClientSpec) *OAuthClient {
	webURL := strings.TrimRight(spec.WebURL, "/")
	return &OAuthClient{
		config: oauth2.Config{
			ClientID:     spec.ClientID,
			ClientSecret: spec.ClientSecret,
			RedirectURL:  spec.CallbackURL,
			Endpoint: oauth2.Endpoint{
				AuthURL:   webURL + "/login/oauth/authorize",
				TokenURL:  webURL + "/login/oauth/access_token",
				AuthStyle: oauth2.AuthStyleInParams,
			},
			Scopes: signInScopes,
		},
		apiURL:     strings.TrimRight(spec.APIURL, "/") + "/",
		httpClient: spec.HTTPClient,
	}
}

func (c *OAuthClient) AuthorizationURL(state, codeVerifier string) string {
	return c.config.AuthCodeURL(state, oauth2.S256ChallengeOption(codeVerifier))
}

func (c *OAuthClient) ExchangeCodeForUser(ctx context.Context, code, codeVerifier string) (*User, error) {
	exchangeCtx := context.WithValue(ctx, oauth2.HTTPClient, c.httpClient)
	token, err := c.config.Exchange(exchangeCtx, code, oauth2.VerifierOption(codeVerifier))
	if err != nil {
		return nil, fmt.Errorf("exchange GitHub authorization code: %w", err)
	}

	api, err := c.userAPI(token.AccessToken)
	if err != nil {
		return nil, err
	}
	profile, _, err := api.Users.Get(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("get GitHub user: %w", err)
	}
	emails, _, err := api.Users.ListEmails(ctx, &gogithub.ListOptions{PerPage: 100})
	if err != nil {
		return nil, fmt.Errorf("list GitHub user emails: %w", err)
	}

	return &User{
		ID:                   profile.GetID(),
		Login:                profile.GetLogin(),
		Name:                 profile.GetName(),
		VerifiedPrimaryEmail: verifiedPrimaryEmail(emails),
	}, nil
}

func (c *OAuthClient) userAPI(accessToken string) (*gogithub.Client, error) {
	baseURL, err := url.Parse(c.apiURL)
	if err != nil {
		return nil, fmt.Errorf("parse GitHub API URL: %w", err)
	}
	api := gogithub.NewClient(c.httpClient).WithAuthToken(accessToken)
	api.BaseURL = baseURL
	return api, nil
}

func verifiedPrimaryEmail(emails []*gogithub.UserEmail) string {
	for _, email := range emails {
		if email.GetPrimary() && email.GetVerified() {
			return email.GetEmail()
		}
	}
	return ""
}
