package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type UserStoreSpec struct {
	SessionFactory db.SessionFactory
}

type userStore struct {
	sessionFactory db.SessionFactory
}

func NewUserStore(spec UserStoreSpec) stores.UserStore {
	return &userStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *userStore) Create(ctx context.Context, user *models.User) error {
	database := s.sessionFactory.New(ctx)
	if err := database.Create(user).Error; err != nil {
		return translateDatabaseError("create user", err)
	}
	return nil
}

func (s *userStore) Get(ctx context.Context, id string) (*models.User, error) {
	database := s.sessionFactory.New(ctx)
	var user models.User
	if err := database.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, translateDatabaseError("get user", err)
	}
	return &user, nil
}

func (s *userStore) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	database := s.sessionFactory.New(ctx)
	var user models.User
	if err := database.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, translateDatabaseError("get user by email", err)
	}
	return &user, nil
}

func (s *userStore) UpdatePasswordHash(ctx context.Context, id, passwordHash string) error {
	database := s.sessionFactory.New(ctx)
	result := database.Model(&models.User{}).Where("id = ?", id).Update("password_hash", passwordHash)
	if result.Error != nil {
		return translateDatabaseError("update user password", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NotFound("User not found.")
	}
	return nil
}
