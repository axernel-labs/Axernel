package pgstore

import (
	"context"

	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/db"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const computeProvidersTable = "compute_providers"

type ComputeProviderStoreSpec struct {
	SessionFactory db.SessionFactory
}

type computeProviderStore struct {
	sessionFactory db.SessionFactory
}

func NewComputeProviderStore(spec ComputeProviderStoreSpec) stores.ComputeProviderStore {
	return &computeProviderStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *computeProviderStore) Create(
	ctx context.Context,
	provider *models.ComputeProvider,
) (*models.ComputeProvider, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(provider).Error; err != nil {
		return nil, translateDatabaseError("create compute provider", err)
	}

	return provider, nil
}

func (s *computeProviderStore) Get(
	ctx context.Context,
	providerID string,
) (*models.ComputeProvider, error) {
	database := s.sessionFactory.New(ctx)

	var provider models.ComputeProvider
	err := database.Where("id = ?", providerID).First(&provider).Error
	if err != nil {
		return nil, translateDatabaseError("get compute provider", err)
	}

	return &provider, nil
}

func (s *computeProviderStore) List(
	ctx context.Context,
	orgID string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ComputeProvider], error) {
	// A platform provider belongs to no organisation, so it is shared by every
	// one of them and reaches its list alongside the organisation's own. One
	// owned by a different organisation stays out.
	query := s.sessionFactory.New(ctx).
		Model(&models.ComputeProvider{}).
		Where("(org_id IS NULL OR org_id = ?)", orgID).
		Where("deletion_timestamp IS NULL").
		Order("created_at ASC, id ASC")

	query = applyResourceAccess(query, clause.Column{Table: computeProvidersTable, Name: resourceIDColumn}, access)
	return paginate[models.ComputeProvider](query, params)
}

func (s *computeProviderStore) UpdateName(
	ctx context.Context,
	orgID string,
	providerID string,
	name string,
) (*models.ComputeProvider, error) {
	var provider models.ComputeProvider
	result := s.sessionFactory.New(ctx).
		Model(&provider).
		Clauses(clause.Returning{}).
		Where("id = ? AND org_id = ? AND deletion_timestamp IS NULL", providerID, orgID).
		Update("name", name)
	if result.Error != nil {
		return nil, translateDatabaseError("update compute provider name", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, translateDatabaseError("update compute provider name", gorm.ErrRecordNotFound)
	}
	return &provider, nil
}

func (s *computeProviderStore) GetPlatformProviderByName(
	ctx context.Context,
	name string,
) (*models.ComputeProvider, error) {
	database := s.sessionFactory.New(ctx)

	var provider models.ComputeProvider
	err := database.
		Where("org_id IS NULL").
		Where("name = ?", name).
		First(&provider).Error
	if err != nil {
		return nil, translateDatabaseError("get platform compute provider", err)
	}

	return &provider, nil
}

func (s *computeProviderStore) UpdatePlatform(
	ctx context.Context,
	provider *models.ComputeProvider,
) (*models.ComputeProvider, error) {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.ComputeProvider{}).
		Where("id = ? AND org_id IS NULL", provider.ID).
		Select(
			"Configuration",
			"CredentialSecretID",
			"PreloadImages",
			"MaxLifetimeMinutes",
			"IdleTimeoutMinutes",
		).
		Updates(provider)
	if result.Error != nil {
		return nil, translateDatabaseError("update platform compute provider", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, translateDatabaseError("update platform compute provider", gorm.ErrRecordNotFound)
	}

	return s.Get(ctx, provider.ID)
}

func (s *computeProviderStore) ClearDefault(ctx context.Context, orgID *string) error {
	query := s.sessionFactory.New(ctx).
		Model(&models.ComputeProvider{}).
		Where("is_default = ?", true)

	if orgID == nil {
		query = query.Where("org_id IS NULL")
	} else {
		query = query.Where("org_id = ?", *orgID)
	}

	if err := query.Update("is_default", false).Error; err != nil {
		return translateDatabaseError("clear compute provider default", err)
	}

	return nil
}

func (s *computeProviderStore) SetDefault(ctx context.Context, providerID string) error {
	result := s.sessionFactory.New(ctx).
		Model(&models.ComputeProvider{}).
		Where("id = ?", providerID).
		Update("is_default", true)

	if result.Error != nil {
		return translateDatabaseError("set compute provider default", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("set compute provider default", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *computeProviderStore) GetDefault(
	ctx context.Context,
	orgID *string,
) (*models.ComputeProvider, error) {
	query := s.sessionFactory.New(ctx).
		Where("is_default = ?", true).
		Where("deletion_timestamp IS NULL")

	if orgID == nil {
		query = query.Where("org_id IS NULL")
	} else {
		query = query.Where("org_id = ?", *orgID)
	}

	var provider models.ComputeProvider
	if err := query.First(&provider).Error; err != nil {
		return nil, translateDatabaseError("get default compute provider", err)
	}

	return &provider, nil
}

func (s *computeProviderStore) GetAvailableForOrganisation(
	ctx context.Context,
	orgID string,
	providerID string,
) (*models.ComputeProvider, error) {
	database := s.sessionFactory.New(ctx)

	var provider models.ComputeProvider
	err := database.
		Where("id = ?", providerID).
		Where("(org_id IS NULL OR org_id = ?)", orgID).
		Where("deletion_timestamp IS NULL").
		First(&provider).Error
	if err != nil {
		return nil, translateDatabaseError("get available compute provider", err)
	}

	return &provider, nil
}
