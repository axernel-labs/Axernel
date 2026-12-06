package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
)

type OrganisationMembershipStoreSpec struct {
	SessionFactory db.SessionFactory
}

type organisationMembershipStore struct {
	sessionFactory db.SessionFactory
}

func NewOrganisationMembershipStore(spec OrganisationMembershipStoreSpec) stores.OrganisationMembershipStore {
	return &organisationMembershipStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *organisationMembershipStore) Create(ctx context.Context, membership *models.OrganisationMembership) error {
	database := s.sessionFactory.New(ctx)
	if err := database.Create(membership).Error; err != nil {
		return translateDatabaseError("create organisation membership", err)
	}
	return nil
}

func (s *organisationMembershipStore) Get(
	ctx context.Context,
	organisationID, userID string,
) (*models.OrganisationMembership, error) {
	database := s.sessionFactory.New(ctx)
	var membership models.OrganisationMembership
	err := database.Where("organisation_id = ? AND user_id = ?", organisationID, userID).
		First(&membership).Error
	if err != nil {
		return nil, translateDatabaseError("get organisation membership", err)
	}
	return &membership, nil
}

func (s *organisationMembershipStore) UpdateRole(
	ctx context.Context,
	organisationID, userID string,
	role auth.OrganisationRole,
) error {
	database := s.sessionFactory.New(ctx)
	result := database.Model(&models.OrganisationMembership{}).
		Where("organisation_id = ? AND user_id = ?", organisationID, userID).
		Update("role", role)
	if result.Error != nil {
		return translateDatabaseError("update organisation membership role", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update organisation membership role", gorm.ErrRecordNotFound)
	}
	return nil
}

func (s *organisationMembershipStore) Delete(ctx context.Context, organisationID, userID string) error {
	database := s.sessionFactory.New(ctx)
	result := database.Where("organisation_id = ? AND user_id = ?", organisationID, userID).
		Delete(&models.OrganisationMembership{})
	if result.Error != nil {
		return translateDatabaseError("delete organisation membership", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("delete organisation membership", gorm.ErrRecordNotFound)
	}
	return nil
}

func (s *organisationMembershipStore) List(
	ctx context.Context,
	organisationID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.OrganisationMembership], error) {
	database := s.sessionFactory.New(ctx)
	query := database.Model(&models.OrganisationMembership{}).
		Preload("User").
		Where("organisation_id = ?", organisationID).
		Order("created_at ASC, id ASC")
	return paginate[models.OrganisationMembership](query, params)
}

func (s *organisationMembershipStore) ListForUser(
	ctx context.Context, filter stores.UserMembershipFilter, params stores.ListParams,
) (*stores.PaginatedResult[models.OrganisationMembership], error) {
	database := s.sessionFactory.New(ctx)
	query := database.Model(&models.OrganisationMembership{}).
		Preload("Organisation").
		Where("user_id = ?", filter.UserID).
		Order("created_at ASC, id ASC")
	if filter.OrganisationID != "" {
		query = query.Where("organisation_id = ?", filter.OrganisationID)
	}
	return paginate[models.OrganisationMembership](query, params)
}

func (s *organisationMembershipStore) CountByRole(
	ctx context.Context, organisationID string, role auth.OrganisationRole,
) (int64, error) {
	database := s.sessionFactory.New(ctx)
	var count int64
	err := database.Model(&models.OrganisationMembership{}).
		Where("organisation_id = ? AND role = ?", organisationID, role).
		Count(&count).Error
	if err != nil {
		return 0, translateDatabaseError("count organisation memberships by role", err)
	}
	return count, nil
}
