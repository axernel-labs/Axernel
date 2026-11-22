package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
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

func (s *userStore) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	database := s.sessionFactory.New(ctx)
	var user models.User
	if err := database.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, translateDatabaseError("get user by email", err)
	}
	return &user, nil
}
