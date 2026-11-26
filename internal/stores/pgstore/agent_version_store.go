package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type AgentVersionStoreSpec struct {
	SessionFactory db.SessionFactory
}

type agentVersionStore struct {
	sessionFactory db.SessionFactory
}

func NewAgentVersionStore(spec AgentVersionStoreSpec) stores.AgentVersionStore {
	return &agentVersionStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *agentVersionStore) Create(
	ctx context.Context,
	version *models.AgentVersion,
) (*models.AgentVersion, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(version).Error; err != nil {
		return nil, translateDatabaseError("create agent version", err)
	}

	return version, nil
}

func (s *agentVersionStore) Get(
	ctx context.Context,
	id string,
) (*models.AgentVersion, error) {
	database := s.sessionFactory.New(ctx)

	var version models.AgentVersion
	err := database.Where("id = ?", id).First(&version).Error
	if err != nil {
		return nil, translateDatabaseError("get agent version", err)
	}

	return &version, nil
}

func (s *agentVersionStore) GetForProject(
	ctx context.Context,
	projectID string,
	versionID string,
) (*models.AgentVersion, error) {
	database := s.sessionFactory.New(ctx)

	var version models.AgentVersion
	err := database.
		Select("agent_versions.*").
		Joins("JOIN agents ON agents.id = agent_versions.agent_id").
		Where("agent_versions.id = ?", versionID).
		Where("agents.project_id = ?", projectID).
		First(&version).Error
	if err != nil {
		return nil, translateDatabaseError("get project agent version", err)
	}

	return &version, nil
}

func (s *agentVersionStore) ListForAgent(
	ctx context.Context,
	agentID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.AgentVersion], error) {
	database := s.sessionFactory.New(ctx)
	query := database.
		Model(&models.AgentVersion{}).
		Where("agent_id = ?", agentID).
		Order("version ASC")

	return paginate[models.AgentVersion](query, params)
}
