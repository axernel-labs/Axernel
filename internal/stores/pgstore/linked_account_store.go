package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type LinkedAccountStoreSpec struct {
	SessionFactory db.SessionFactory
}

type linkedAccountStore struct {
	sessionFactory db.SessionFactory
}

func NewLinkedAccountStore(spec LinkedAccountStoreSpec) stores.LinkedAccountStore {
	return &linkedAccountStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *linkedAccountStore) Create(ctx context.Context, account *models.LinkedAccount) error {
	database := s.sessionFactory.New(ctx)
	if err := database.Create(account).Error; err != nil {
		return translateDatabaseError("create linked account", err)
	}
	return nil
}

func (s *linkedAccountStore) GetByProviderAndAccountID(
	ctx context.Context, provider auth.OAuthProvider, providerAccountID string,
) (*models.LinkedAccount, error) {
	database := s.sessionFactory.New(ctx)
	var account models.LinkedAccount
	err := database.Where("provider = ? AND provider_account_id = ?", provider, providerAccountID).First(&account).Error
	if err != nil {
		return nil, translateDatabaseError("get linked account", err)
	}
	return &account, nil
}
