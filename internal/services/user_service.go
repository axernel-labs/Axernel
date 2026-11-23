package services

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type UserService interface {
	GetCurrent(ctx context.Context) (*models.User, error)
	ChangePassword(ctx context.Context, currentPassword, newPassword string) error
}

type UserServiceSpec struct {
	Users          stores.UserStore
	RefreshTokens  stores.RefreshTokenStore
	AtomicExecutor stores.AtomicExecutor
}

type userService struct {
	users          stores.UserStore
	refreshTokens  stores.RefreshTokenStore
	atomicExecutor stores.AtomicExecutor
}

func NewUserService(spec UserServiceSpec) UserService {
	return &userService{
		users:          spec.Users,
		refreshTokens:  spec.RefreshTokens,
		atomicExecutor: spec.AtomicExecutor,
	}
}

func (s *userService) GetCurrent(ctx context.Context) (*models.User, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	return s.users.Get(ctx, userID)
}

func (s *userService) ChangePassword(ctx context.Context, currentPassword, newPassword string) error {
	user, err := s.GetCurrent(ctx)
	if err != nil {
		return err
	}
	if err := requirePassword(user, currentPassword); err != nil {
		return err
	}
	newHash, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}

	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.users.UpdatePasswordHash(txCtx, user.ID, newHash); err != nil {
			return err
		}
		return s.refreshTokens.RevokeAllForUser(txCtx, user.ID, time.Now().UTC())
	})
}

func currentUserID(ctx context.Context) (string, error) {
	identity, found := auth.IdentityFromContext(ctx)
	if !found {
		return "", apperrors.Unauthenticated("Authentication is required.")
	}
	if identity.Principal.Kind != auth.PrincipalKindUser || identity.Principal.ID == "" {
		return "", apperrors.Forbidden("Requires a signed-in user.")
	}
	return identity.Principal.ID, nil
}

func requirePassword(user *models.User, password string) error {
	if user.PasswordHash == nil {
		return apperrors.InvalidRequest("This account has no password.")
	}
	matches, err := auth.PasswordMatches(*user.PasswordHash, password)
	if err != nil {
		return apperrors.Internal("Unable to verify password.", err)
	}
	if !matches {
		return apperrors.InvalidRequest("Current password is incorrect.")
	}
	return nil
}
