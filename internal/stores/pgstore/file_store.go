package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm/clause"
)

const filesTable = "files"

type FileStoreSpec struct {
	SessionFactory db.SessionFactory
}

type fileStore struct {
	sessionFactory db.SessionFactory
}

func NewFileStore(spec FileStoreSpec) stores.FileStore {
	return &fileStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *fileStore) Create(
	ctx context.Context,
	file *models.File,
) (*models.File, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(file).Error; err != nil {
		return nil, translateDatabaseError("create file", err)
	}

	return file, nil
}

func (s *fileStore) Get(
	ctx context.Context,
	fileID string,
) (*models.File, error) {
	database := s.sessionFactory.New(ctx)

	var file models.File
	err := database.
		Where("id = ?", fileID).
		First(&file).
		Error
	if err != nil {
		return nil, translateDatabaseError("get file", err)
	}

	return &file, nil
}

func (s *fileStore) List(
	ctx context.Context,
	orgID string,
	projectID *string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.File], error) {
	database := s.sessionFactory.New(ctx)

	query := database.
		Model(&models.File{}).
		Where("org_id = ?", orgID).
		Order("created_at ASC, id ASC")

	if projectID == nil {
		query = query.Where("project_id IS NULL")
	} else {
		query = query.Where("project_id = ?", *projectID)
	}

	query = applyResourceAccess(
		query,
		clause.Column{
			Table: filesTable,
			Name:  resourceIDColumn,
		},
		access,
	)

	return paginate[models.File](query, params)
}
