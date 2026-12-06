package pgstore

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const mcpAuthorizationsTable = "mcp_authorizations"

type MCPAuthorizationStoreSpec struct {
	SessionFactory db.SessionFactory
}

type mcpAuthorizationStore struct {
	sessionFactory db.SessionFactory
}

func NewMCPAuthorizationStore(spec MCPAuthorizationStoreSpec) stores.MCPAuthorizationStore {
	return &mcpAuthorizationStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *mcpAuthorizationStore) Create(
	ctx context.Context,
	authorization *models.MCPAuthorization,
) (*models.MCPAuthorization, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(authorization).Error; err != nil {
		return nil, translateDatabaseError("create MCP authorization", err)
	}

	return authorization, nil
}

func (s *mcpAuthorizationStore) Get(
	ctx context.Context,
	authorizationID string,
) (*models.MCPAuthorization, error) {
	database := s.sessionFactory.New(ctx)

	var authorization models.MCPAuthorization
	err := database.
		Where("id = ?", authorizationID).
		Where("deleted_at IS NULL").
		First(&authorization).
		Error
	if err != nil {
		return nil, translateDatabaseError("get MCP authorization", err)
	}

	return &authorization, nil
}

func (s *mcpAuthorizationStore) GetForUpdate(
	ctx context.Context,
	authorizationID string,
) (*models.MCPAuthorization, error) {
	database := s.sessionFactory.New(ctx)

	var authorization models.MCPAuthorization
	err := database.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", authorizationID).
		Where("deleted_at IS NULL").
		First(&authorization).
		Error
	if err != nil {
		return nil, translateDatabaseError("lock MCP authorization", err)
	}

	return &authorization, nil
}

func (s *mcpAuthorizationStore) UpdateRevisionAndStatus(
	ctx context.Context,
	authorization *models.MCPAuthorization,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.MCPAuthorization{}).
		Where("id = ?", authorization.ID).
		Where("deletion_timestamp IS NULL AND deleted_at IS NULL").
		Select("Revision", "Status").
		Updates(authorization)
	if result.Error != nil {
		return translateDatabaseError("update MCP authorization revision and status", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update MCP authorization revision and status", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *mcpAuthorizationStore) UpdateStatusForRevision(
	ctx context.Context,
	authorizationID string,
	revision int64,
	status models.MCPAuthorizationStatus,
) (bool, error) {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.MCPAuthorization{}).
		Where("id = ? AND revision = ?", authorizationID, revision).
		Where("deletion_timestamp IS NULL AND deleted_at IS NULL").
		Select("Status").
		Updates(&models.MCPAuthorization{Status: status})
	if result.Error != nil {
		return false, translateDatabaseError("update MCP authorization verification status", result.Error)
	}

	return result.RowsAffected > 0, nil
}

func (s *mcpAuthorizationStore) UpdateDeletionTimestamp(
	ctx context.Context,
	authorizationID string,
	requestedAt time.Time,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.MCPAuthorization{}).
		Where("id = ?", authorizationID).
		Where("deleted_at IS NULL").
		Update("deletion_timestamp", requestedAt)
	if result.Error != nil {
		return translateDatabaseError("update MCP authorization deletion timestamp", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update MCP authorization deletion timestamp", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *mcpAuthorizationStore) SoftDelete(
	ctx context.Context,
	authorizationID string,
	deletedAt time.Time,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.MCPAuthorization{}).
		Where("id = ?", authorizationID).
		Where("deleted_at IS NULL").
		Update("deleted_at", deletedAt)
	if result.Error != nil {
		return translateDatabaseError("soft delete MCP authorization", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("soft delete MCP authorization", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *mcpAuthorizationStore) ClearCredentialSecret(
	ctx context.Context,
	authorizationID string,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.MCPAuthorization{}).
		Where("id = ?", authorizationID).
		Update("credential_secret_id", nil)
	if result.Error != nil {
		return translateDatabaseError("clear MCP authorization credential secret", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("clear MCP authorization credential secret", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *mcpAuthorizationStore) List(
	ctx context.Context,
	projectID string,
	connectionID string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.MCPAuthorization], error) {
	database := s.sessionFactory.New(ctx)

	query := database.
		Model(&models.MCPAuthorization{}).
		Where("project_id = ?", projectID).
		Where("connection_id = ?", connectionID).
		Where("deleted_at IS NULL").
		Order("created_at ASC, id ASC")

	query = applyResourceAccess(
		query,
		clause.Column{
			Table: mcpAuthorizationsTable,
			Name:  resourceIDColumn,
		},
		access,
	)

	return paginate[models.MCPAuthorization](query, params)
}
