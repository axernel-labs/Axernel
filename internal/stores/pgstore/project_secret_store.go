package pgstore

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const projectSecretsTable = "project_secrets"

const agentVersionBindsSecret = `agent_versions.spec->'environmentSecrets' @> ?::jsonb`

type ProjectSecretStoreSpec struct {
	SessionFactory db.SessionFactory
}

type projectSecretStore struct {
	sessionFactory db.SessionFactory
}

func NewProjectSecretStore(spec ProjectSecretStoreSpec) stores.ProjectSecretStore {
	return &projectSecretStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *projectSecretStore) Create(ctx context.Context, secret *models.ProjectSecret) (*models.ProjectSecret, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Omit(clause.Associations).Create(secret).Error; err != nil {
		return nil, translateDatabaseError("create project secret", err)
	}
	return secret, nil
}

func (s *projectSecretStore) Get(ctx context.Context, id string) (*models.ProjectSecret, error) {
	database := s.sessionFactory.New(ctx)

	var secret models.ProjectSecret
	err := database.Preload("CurrentVersion").Where("id = ?", id).First(&secret).Error
	if err != nil {
		return nil, translateDatabaseError("get project secret", err)
	}
	return &secret, nil
}

func (s *projectSecretStore) GetForUpdate(ctx context.Context, id string) (*models.ProjectSecret, error) {
	database := s.sessionFactory.New(ctx)

	var secret models.ProjectSecret
	err := database.
		Clauses(clause.Locking{Strength: rowLockStrengthUpdate}).
		Preload("CurrentVersion").
		Where("id = ?", id).
		First(&secret).
		Error
	if err != nil {
		return nil, translateDatabaseError("lock project secret for update", err)
	}
	return &secret, nil
}

func (s *projectSecretStore) ListForProject(
	ctx context.Context,
	projectID string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ProjectSecret], error) {
	database := s.sessionFactory.New(ctx)
	query := database.
		Model(&models.ProjectSecret{}).
		Preload("CurrentVersion").
		Where("project_id = ?", projectID).
		Order("created_at ASC, id ASC")

	query = applyResourceAccess(
		query,
		clause.Column{Table: projectSecretsTable, Name: resourceIDColumn},
		access,
	)

	return paginate[models.ProjectSecret](query, params)
}

func (s *projectSecretStore) UpdateNameAndDescription(
	ctx context.Context,
	secretID string,
	name string,
	description string,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.ProjectSecret{}).
		Where("id = ?", secretID).
		Updates(map[string]any{"name": name, "description": description})
	if result.Error != nil {
		return translateDatabaseError("update project secret name and description", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update project secret name and description", gorm.ErrRecordNotFound)
	}
	return nil
}

func (s *projectSecretStore) SetCurrentVersion(ctx context.Context, secretID, versionID string) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.ProjectSecret{}).
		Where("id = ?", secretID).
		Update("current_version_id", versionID)
	if result.Error != nil {
		return translateDatabaseError("set project secret current version", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("set project secret current version", gorm.ErrRecordNotFound)
	}
	return nil
}

func (s *projectSecretStore) Delete(ctx context.Context, secretID string) error {
	database := s.sessionFactory.New(ctx)

	result := database.Where("id = ?", secretID).Delete(&models.ProjectSecret{})
	if result.Error != nil {
		return translateDatabaseError("delete project secret", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("delete project secret", gorm.ErrRecordNotFound)
	}
	return nil
}

func (s *projectSecretStore) IsBound(ctx context.Context, secretID string) (bool, error) {
	database := s.sessionFactory.New(ctx)

	binding, err := json.Marshal([]map[string]string{{"secretId": secretID}})
	if err != nil {
		return false, fmt.Errorf("encode secret binding: %w", err)
	}

	boundByCurrentAgentVersion := database.
		Table("agents").
		Select("1").
		Joins("JOIN agent_versions ON agent_versions.id = agents.current_version_id").
		Where(agentVersionBindsSecret, string(binding))

	boundByOpenSession := database.
		Table("sessions").
		Select("1").
		Joins("JOIN agent_versions ON agent_versions.id = sessions.agent_version_id").
		Where("sessions.closed_at IS NULL").
		Where(agentVersionBindsSecret, string(binding))

	var bound bool
	err = database.
		Raw("SELECT EXISTS (?) OR EXISTS (?)", boundByCurrentAgentVersion, boundByOpenSession).
		Scan(&bound).
		Error
	if err != nil {
		return false, translateDatabaseError("check project secret bindings", err)
	}
	return bound, nil
}
