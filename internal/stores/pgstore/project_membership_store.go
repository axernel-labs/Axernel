package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProjectMembershipStoreSpec struct {
	SessionFactory db.SessionFactory
}

type projectMembershipStore struct {
	sessionFactory db.SessionFactory
}

func NewProjectMembershipStore(spec ProjectMembershipStoreSpec) stores.ProjectMembershipStore {
	return &projectMembershipStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *projectMembershipStore) Create(ctx context.Context, membership *models.ProjectMembership) error {
	database := s.sessionFactory.New(ctx)
	if err := database.Create(membership).Error; err != nil {
		return translateDatabaseError("create project membership", err)
	}
	return nil
}

func (s *projectMembershipStore) Get(ctx context.Context, projectID, userID string) (*models.ProjectMembership, error) {
	database := s.sessionFactory.New(ctx)
	var membership models.ProjectMembership
	err := database.Where("project_id = ? AND user_id = ?", projectID, userID).
		First(&membership).Error
	if err != nil {
		return nil, translateDatabaseError("get project membership", err)
	}
	return &membership, nil
}

func (s *projectMembershipStore) UpdateRole(ctx context.Context, projectID, userID string, role auth.ProjectRole) error {
	database := s.sessionFactory.New(ctx)
	result := database.Model(&models.ProjectMembership{}).
		Where("project_id = ? AND user_id = ?", projectID, userID).
		Update("role", role)
	if result.Error != nil {
		return translateDatabaseError("update project membership role", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update project membership role", gorm.ErrRecordNotFound)
	}
	return nil
}

func (s *projectMembershipStore) Delete(ctx context.Context, projectID, userID string) error {
	database := s.sessionFactory.New(ctx)
	result := database.Where("project_id = ? AND user_id = ?", projectID, userID).
		Delete(&models.ProjectMembership{})
	if result.Error != nil {
		return translateDatabaseError("delete project membership", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("delete project membership", gorm.ErrRecordNotFound)
	}
	return nil
}

func (s *projectMembershipStore) List(
	ctx context.Context,
	projectID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ProjectMembership], error) {
	database := s.sessionFactory.New(ctx)
	query := database.Model(&models.ProjectMembership{}).
		Preload("User").
		Where("project_id = ?", projectID).
		Order("created_at ASC, id ASC")
	return paginate[models.ProjectMembership](query, params)
}

func (s *projectMembershipStore) ListForUserInOrganisation(
	ctx context.Context, organisationID, userID string,
) ([]models.ProjectMembership, error) {
	database := s.sessionFactory.New(ctx)
	memberships := make([]models.ProjectMembership, 0)
	err := database.Where("org_id = ? AND user_id = ?", organisationID, userID).Find(&memberships).Error
	if err != nil {
		return nil, translateDatabaseError("list project memberships for user", err)
	}
	return memberships, nil
}

func (s *projectMembershipStore) GetForUpdate(
	ctx context.Context, projectID, userID string,
) (*models.ProjectMembership, error) {
	database := s.sessionFactory.New(ctx)
	var membership models.ProjectMembership
	err := database.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("project_id = ? AND user_id = ?", projectID, userID).
		First(&membership).Error
	if err != nil {
		return nil, translateDatabaseError("lock project membership", err)
	}
	return &membership, nil
}
