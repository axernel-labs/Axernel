package services

import (
	"cmp"
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/github"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type AuthenticationService interface {
	Signup(ctx context.Context, input SignupInput) (*SignedInUser, error)
	Login(ctx context.Context, email, password string) (*SignedInUser, error)
	Refresh(ctx context.Context, refreshToken string) (*SignedInUser, error)
	Logout(ctx context.Context, refreshToken string) error
	StartGitHubSignIn(ctx context.Context, returnTo string) (*OAuthSignInStart, error)
	CompleteGitHubSignIn(ctx context.Context, input CompleteOAuthSignInInput) (*OAuthSignInResult, error)
}

type GitHubOAuthClient interface {
	AuthorizationURL(state, codeVerifier string) string
	ExchangeCodeForUser(ctx context.Context, code, codeVerifier string) (*github.User, error)
}

type OAuthSignInStart struct {
	AuthorizationURL string
	SignedAttempt    string
	AttemptExpiresAt time.Time
}

type CompleteOAuthSignInInput struct {
	Code          string
	State         string
	SignedAttempt string
}

type OAuthSignInResult struct {
	SignedInUser *SignedInUser
	ReturnTo     string
}

type SignupInput struct {
	Name             string
	Email            string
	Password         string
	OrganisationName string
}

type SignedInUser struct {
	User                  *models.User
	AccessToken           string
	AccessTokenExpiresAt  time.Time
	RefreshToken          string
	RefreshTokenExpiresAt time.Time
}

type AuthenticationServiceSpec struct {
	Users              stores.UserStore
	RefreshTokens      stores.RefreshTokenStore
	LinkedAccounts     stores.LinkedAccountStore
	AccessTokenService auth.AccessTokenService
	HMACSigner         auth.HMACSigner
	GitHubOAuth        GitHubOAuthClient
	AtomicExecutor     stores.AtomicExecutor
	Onboarding         OrganisationOnboarding
	SignupEnabled      bool
}

type authenticationService struct {
	users              stores.UserStore
	refreshTokens      stores.RefreshTokenStore
	linkedAccounts     stores.LinkedAccountStore
	accessTokenService auth.AccessTokenService
	hmacSigner         auth.HMACSigner
	gitHubOAuth        GitHubOAuthClient
	atomicExecutor     stores.AtomicExecutor
	onboarding         OrganisationOnboarding
	signupEnabled      bool
}

func NewAuthenticationService(spec AuthenticationServiceSpec) AuthenticationService {
	return &authenticationService{
		users:              spec.Users,
		refreshTokens:      spec.RefreshTokens,
		linkedAccounts:     spec.LinkedAccounts,
		accessTokenService: spec.AccessTokenService,
		hmacSigner:         spec.HMACSigner,
		gitHubOAuth:        spec.GitHubOAuth,
		atomicExecutor:     spec.AtomicExecutor,
		onboarding:         spec.Onboarding,
		signupEnabled:      spec.SignupEnabled,
	}
}

func (s *authenticationService) Signup(ctx context.Context, input SignupInput) (*SignedInUser, error) {
	if !s.signupEnabled {
		return nil, apperrors.SignupDisabled()
	}

	var signedIn *SignedInUser
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		onboarded, err := s.onboarding.CreateOrganisationWithAdmin(txCtx, CreateOrganisationWithAdminInput{
			OrganisationName: input.OrganisationName,
			AdminName:        input.Name,
			AdminEmail:       input.Email,
			AdminPassword:    &input.Password,
			ProjectName:      DefaultProjectName,
		})
		if err != nil {
			return err
		}
		signedIn, err = s.signIn(txCtx, onboarded.Admin)
		return err
	})
	if err != nil {
		return nil, err
	}
	return signedIn, nil
}

func (s *authenticationService) Refresh(ctx context.Context, refreshToken string) (*SignedInUser, error) {
	var signedIn *SignedInUser
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		revoked, err := s.refreshTokens.RevokeActive(txCtx, auth.HashRefreshCredential(refreshToken), time.Now().UTC())
		if apperrors.IsNotFound(err) {
			return apperrors.Unauthenticated("Invalid or expired refresh token.")
		}
		if err != nil {
			return err
		}
		user, err := s.users.Get(txCtx, revoked.UserID)
		if err != nil {
			return err
		}
		signedIn, err = s.signIn(txCtx, user)
		return err
	})
	if err != nil {
		return nil, err
	}
	return signedIn, nil
}

func (s *authenticationService) Logout(ctx context.Context, refreshToken string) error {
	_, err := s.refreshTokens.RevokeActive(ctx, auth.HashRefreshCredential(refreshToken), time.Now().UTC())
	if apperrors.IsNotFound(err) {
		return nil
	}
	return err
}

func (s *authenticationService) Login(ctx context.Context, email, password string) (*SignedInUser, error) {
	user, err := s.verifyPassword(ctx, email, password)
	if err != nil {
		return nil, err
	}
	return s.signIn(ctx, user)
}

func (s *authenticationService) StartGitHubSignIn(ctx context.Context, returnTo string) (*OAuthSignInStart, error) {
	if s.gitHubOAuth == nil {
		return nil, apperrors.NotFound("GitHub sign-in is not configured.")
	}

	attempt := auth.NewOAuthSignInAttempt(auth.OAuthProviderGitHub, returnTo, time.Now().UTC())
	signedAttempt, err := attempt.Sign(s.hmacSigner)
	if err != nil {
		return nil, apperrors.Internal("Unable to start GitHub sign-in.", err)
	}

	return &OAuthSignInStart{
		AuthorizationURL: s.gitHubOAuth.AuthorizationURL(attempt.State, attempt.CodeVerifier),
		SignedAttempt:    signedAttempt,
		AttemptExpiresAt: attempt.ExpiresAt,
	}, nil
}

func (s *authenticationService) CompleteGitHubSignIn(
	ctx context.Context, input CompleteOAuthSignInInput,
) (*OAuthSignInResult, error) {
	if s.gitHubOAuth == nil {
		return nil, apperrors.NotFound("GitHub sign-in is not configured.")
	}

	attempt, err := auth.VerifyOAuthSignInAttempt(s.hmacSigner, input.SignedAttempt, time.Now().UTC())
	switch {
	case errors.Is(err, auth.ErrOAuthSignInAttemptExpired):
		return nil, apperrors.OAuthStateExpired()
	case err != nil, !attempt.Matches(auth.OAuthProviderGitHub, input.State), input.Code == "":
		return nil, apperrors.OAuthStateInvalid()
	}

	gitHubUser, err := s.gitHubOAuth.ExchangeCodeForUser(ctx, input.Code, attempt.CodeVerifier)
	if err != nil {
		return nil, apperrors.OAuthProviderFailed(err)
	}
	if gitHubUser.VerifiedPrimaryEmail == "" {
		return nil, apperrors.OAuthEmailUnverified()
	}

	var signedIn *SignedInUser
	err = s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		user, err := s.linkedGitHubUser(txCtx, gitHubUser)
		if apperrors.IsNotFound(err) {
			user, err = s.signUpGitHubUser(txCtx, gitHubUser)
		}
		if err != nil {
			return err
		}
		signedIn, err = s.signIn(txCtx, user)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &OAuthSignInResult{SignedInUser: signedIn, ReturnTo: attempt.ReturnTo}, nil
}

func (s *authenticationService) linkedGitHubUser(ctx context.Context, gitHubUser *github.User) (*models.User, error) {
	linkedAccount, err := s.linkedAccounts.GetByProviderAndAccountID(
		ctx, auth.OAuthProviderGitHub, gitHubAccountID(gitHubUser),
	)
	if err != nil {
		return nil, err
	}
	return s.users.Get(ctx, linkedAccount.UserID)
}

func (s *authenticationService) signUpGitHubUser(ctx context.Context, gitHubUser *github.User) (*models.User, error) {
	email := strings.ToLower(gitHubUser.VerifiedPrimaryEmail)
	_, err := s.users.GetByEmail(ctx, email)
	switch {
	case err == nil:
		return nil, apperrors.AccountExists()
	case !apperrors.IsNotFound(err):
		return nil, err
	}

	if !s.signupEnabled {
		return nil, apperrors.SignupDisabled()
	}
	name := cmp.Or(strings.TrimSpace(gitHubUser.Name), gitHubUser.Login)
	onboarded, err := s.onboarding.CreateOrganisationWithAdmin(ctx, CreateOrganisationWithAdminInput{
		OrganisationName: name + "'s organisation",
		AdminName:        name,
		AdminEmail:       email,
		ProjectName:      DefaultProjectName,
	})
	if err != nil {
		return nil, err
	}
	err = s.linkedAccounts.Create(ctx, &models.LinkedAccount{
		UserID:            onboarded.Admin.ID,
		Provider:          auth.OAuthProviderGitHub,
		ProviderAccountID: gitHubAccountID(gitHubUser),
		ProviderEmail:     email,
	})
	if err != nil {
		return nil, err
	}
	return onboarded.Admin, nil
}

func gitHubAccountID(gitHubUser *github.User) string {
	return strconv.FormatInt(gitHubUser.ID, 10)
}

func (s *authenticationService) verifyPassword(ctx context.Context, email, password string) (*models.User, error) {
	invalidCredentialsErr := apperrors.Unauthenticated("Invalid email or password.")

	user, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	switch {
	case apperrors.IsNotFound(err):
		auth.RunDecoyPasswordCheck(password)
		return nil, invalidCredentialsErr
	case err != nil:
		return nil, err
	case user.PasswordHash == nil:
		auth.RunDecoyPasswordCheck(password)
		return nil, invalidCredentialsErr
	}

	matches, err := auth.PasswordMatches(*user.PasswordHash, password)
	if err != nil {
		return nil, apperrors.Internal("Unable to verify password.", err)
	}
	if !matches {
		return nil, invalidCredentialsErr
	}
	return user, nil
}

func (s *authenticationService) signIn(ctx context.Context, user *models.User) (*SignedInUser, error) {
	now := time.Now().UTC()
	accessToken, accessTokenExpiresAt, err := s.accessTokenService.Issue(user.ID, now)
	if err != nil {
		return nil, apperrors.Internal("Unable to issue access token.", err)
	}

	refreshCredential := auth.NewRefreshCredential()
	refreshToken := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: auth.HashRefreshCredential(refreshCredential),
		ExpiresAt: now.Add(auth.RefreshCredentialLifetime),
	}
	if err := s.refreshTokens.Create(ctx, refreshToken); err != nil {
		return nil, err
	}

	return &SignedInUser{
		User:                  user,
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessTokenExpiresAt,
		RefreshToken:          refreshCredential,
		RefreshTokenExpiresAt: refreshToken.ExpiresAt,
	}, nil
}
