package services

import (
	"context"
	"strings"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type AuthenticationService interface {
	Login(ctx context.Context, email, password string) (*SignedInUser, error)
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
	AccessTokenService auth.AccessTokenGenerator
}

type authenticationService struct {
	users              stores.UserStore
	refreshTokens      stores.RefreshTokenStore
	accessTokenService auth.AccessTokenGenerator
}

func NewAuthenticationService(spec AuthenticationServiceSpec) AuthenticationService {
	return &authenticationService{
		users:              spec.Users,
		refreshTokens:      spec.RefreshTokens,
		accessTokenService: spec.AccessTokenService,
	}
}

func (s *authenticationService) Login(ctx context.Context, email, password string) (*SignedInUser, error) {
	user, err := s.verifyPassword(ctx, email, password)
	if err != nil {
		return nil, err
	}
	return s.signIn(ctx, user)
}

func (s *authenticationService) verifyPassword(ctx context.Context, email, password string) (*models.User, error) {
	invalidCredentialsErr := apperrors.Unauthenticated("Invalid email or password.")

	user, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	switch {
	case apperrors.IsNotFound(err):
		return nil, invalidCredentialsErr
	case err != nil:
		return nil, err
	case user.PasswordHash == nil:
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
