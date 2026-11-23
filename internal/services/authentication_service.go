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
	Refresh(ctx context.Context, refreshToken string) (*SignedInUser, error)
	Logout(ctx context.Context, refreshToken string) error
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
	AccessTokenService auth.AccessTokenService
	AtomicExecutor     stores.AtomicExecutor
}

type authenticationService struct {
	users              stores.UserStore
	refreshTokens      stores.RefreshTokenStore
	accessTokenService auth.AccessTokenService
	atomicExecutor     stores.AtomicExecutor
}

func NewAuthenticationService(spec AuthenticationServiceSpec) AuthenticationService {
	return &authenticationService{
		users:              spec.Users,
		refreshTokens:      spec.RefreshTokens,
		accessTokenService: spec.AccessTokenService,
		atomicExecutor:     spec.AtomicExecutor,
	}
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
