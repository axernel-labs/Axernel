package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm/clause"
)

const mcpConnectionsTable = "mcp_connections"

type MCPConnectionStoreSpec struct {
	SessionFactory db.SessionFactory
}

type mcpConnectionStore struct {
	sessionFactory db.SessionFactory
}

func NewMCPConnectionStore(spec MCPConnectionStoreSpec) stores.MCPConnectionStore {
	return &mcpConnectionStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *mcpConnectionStore) Create(
	ctx context.Context,
	connection *models.MCPConnection,
) (*models.MCPConnection, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(connection).Error; err != nil {
		return nil, translateDatabaseError("create MCP connection", err)
	}

	return connection, nil
}

func (s *mcpConnectionStore) Get(
	ctx context.Context,
	connectionID string,
) (*models.MCPConnection, error) {
	database := s.sessionFactory.New(ctx)

	var connection models.MCPConnection
	err := database.
		Where("id = ?", connectionID).
		First(&connection).
		Error
	if err != nil {
		return nil, translateDatabaseError("get MCP connection", err)
	}

	return &connection, nil
}

func (s *mcpConnectionStore) GetByName(
	ctx context.Context,
	organisationID string,
	name string,
) (*models.MCPConnection, error) {
	database := s.sessionFactory.New(ctx)

	var connection models.MCPConnection
	err := database.
		Where("org_id = ? AND name = ?", organisationID, name).
		First(&connection).
		Error
	if err != nil {
		return nil, translateDatabaseError("get MCP connection by name", err)
	}

	return &connection, nil
}

func (s *mcpConnectionStore) List(
	ctx context.Context,
	orgID string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.MCPConnection], error) {
	database := s.sessionFactory.New(ctx)

	query := database.
		Model(&models.MCPConnection{}).
		Where("org_id = ?", orgID).
		Order("created_at ASC, id ASC")

	query = applyResourceAccess(
		query,
		clause.Column{
			Table: mcpConnectionsTable,
			Name:  resourceIDColumn,
		},
		access,
	)

	return paginate[models.MCPConnection](query, params)
}
