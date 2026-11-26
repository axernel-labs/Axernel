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

const agentsTable = "agents"

type AgentStoreSpec struct {
	SessionFactory db.SessionFactory
}

type agentStore struct {
	sessionFactory db.SessionFactory
}

func NewAgentStore(spec AgentStoreSpec) stores.AgentStore {
	return &agentStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *agentStore) Create(
	ctx context.Context,
	agent *models.Agent,
) (*models.Agent, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Omit(clause.Associations).Create(agent).Error; err != nil {
		return nil, translateDatabaseError("create agent", err)
	}

	return agent, nil
}

func (s *agentStore) Get(ctx context.Context, id string) (*models.Agent, error) {
	database := s.sessionFactory.New(ctx)

	var agent models.Agent
	err := database.Preload("CurrentVersion").
		Where("id = ?", id).
		First(&agent).Error
	if err != nil {
		return nil, translateDatabaseError("get agent", err)
	}

	return &agent, nil
}

func (s *agentStore) GetForUpdate(ctx context.Context, id string) (*models.Agent, error) {
	database := s.sessionFactory.New(ctx)

	var agent models.Agent
	err := database.
		Clauses(clause.Locking{Strength: rowLockStrengthUpdate}).
		Preload("CurrentVersion").
		Where("id = ?", id).
		First(&agent).
		Error
	if err != nil {
		return nil, translateDatabaseError("lock agent for update", err)
	}

	return &agent, nil
}

func (s *agentStore) UpdateNameAndDescription(
	ctx context.Context,
	agentID string,
	name string,
	description string,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.Agent{}).
		Where("id = ?", agentID).
		Updates(map[string]any{"name": name, "description": description})
	if result.Error != nil {
		return translateDatabaseError("update agent name and description", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update agent name and description", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *agentStore) List(
	ctx context.Context,
	projectID string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.Agent], error) {
	database := s.sessionFactory.New(ctx)
	query := database.
		Model(&models.Agent{}).
		Preload("CurrentVersion").
		Where("project_id = ?", projectID).
		Order("created_at ASC, id ASC")

	query = applyResourceAccess(
		query,
		clause.Column{Table: agentsTable, Name: resourceIDColumn},
		access,
	)

	return paginate[models.Agent](query, params)
}

func (s *agentStore) SetCurrentVersion(
	ctx context.Context,
	agentID, versionID string,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.Agent{}).
		Where("id = ?", agentID).
		Update("current_version_id", versionID)
	if result.Error != nil {
		return translateDatabaseError("set agent current version", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("set agent current version", gorm.ErrRecordNotFound)
	}

	return nil
}
