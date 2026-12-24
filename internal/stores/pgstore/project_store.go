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

const projectsTable = "projects"

type ProjectStoreSpec struct {
	SessionFactory db.SessionFactory
}

type projectStore struct {
	sessionFactory db.SessionFactory
}

func NewProjectStore(spec ProjectStoreSpec) stores.ProjectStore {
	return &projectStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *projectStore) Create(ctx context.Context, project *models.Project) error {
	database := s.sessionFactory.New(ctx)
	if err := database.Create(project).Error; err != nil {
		return translateDatabaseError("create project", err)
	}
	return nil
}

func (s *projectStore) Get(ctx context.Context, id string) (*models.Project, error) {
	database := s.sessionFactory.New(ctx)
	var project models.Project
	if err := database.Where("id = ?", id).First(&project).Error; err != nil {
		return nil, translateDatabaseError("get project", err)
	}
	return &project, nil
}

func (s *projectStore) List(
	ctx context.Context, organisationID string, access auth.ResourceAccess, params stores.ListParams,
) (*stores.PaginatedResult[models.Project], error) {
	database := s.sessionFactory.New(ctx)
	query := database.Model(&models.Project{}).
		Where("org_id = ?", organisationID).
		Order("created_at ASC, id ASC")
	query = applyResourceAccess(query, clause.Column{Table: projectsTable, Name: resourceIDColumn}, access)
	return paginate[models.Project](query, params)
}

func (s *projectStore) Update(
	ctx context.Context, projectID string, update stores.ProjectUpdate,
) (*models.Project, error) {
	changes := make(map[string]any)
	if update.Name != nil {
		changes["name"] = *update.Name
	}
	if update.CheckpointRetentionCount != nil {
		changes["checkpoint_retention_count"] = *update.CheckpointRetentionCount
	}

	var project models.Project
	result := s.sessionFactory.New(ctx).
		Model(&project).
		Clauses(clause.Returning{}).
		Where("id = ?", projectID).
		Updates(changes)
	if result.Error != nil {
		return nil, translateDatabaseError("update project", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, translateDatabaseError("update project", gorm.ErrRecordNotFound)
	}
	return &project, nil
}
