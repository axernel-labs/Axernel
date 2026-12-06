package migrations

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createAgentsTables() *gormigrate.Migration {
	type Agent struct {
		ID               string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		ProjectID        string    `gorm:"type:uuid;not null"`
		Name             string    `gorm:"not null"`
		Description      string    `gorm:"not null"`
		CurrentVersionID *string   `gorm:"type:uuid"`
		CreatedAt        time.Time `gorm:"not null;default:now()"`
		UpdatedAt        time.Time `gorm:"not null;default:now()"`
	}

	type AgentVersion struct {
		ID                   string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		AgentID              string          `gorm:"type:uuid;not null"`
		Version              int             `gorm:"not null"`
		ConfiguredModelID    string          `gorm:"type:uuid;not null"`
		EnvironmentVersionID string          `gorm:"type:uuid;not null"`
		Spec                 json.RawMessage `gorm:"type:jsonb;not null"`
		CreatedAt            time.Time       `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610230003_create_agents",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Agent{}, &AgentVersion{}); err != nil {
				return fmt.Errorf("create agent tables: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE agent_versions
				ADD CONSTRAINT agent_versions_agent_fk FOREIGN KEY (agent_id) REFERENCES agents(id),
				ADD CONSTRAINT agent_versions_agent_id_unique UNIQUE (agent_id, id),
				ADD CONSTRAINT agent_versions_number_unique UNIQUE (agent_id, version),
				ADD CONSTRAINT agent_versions_configured_model_fk
					FOREIGN KEY (configured_model_id) REFERENCES configured_models(id),
				ADD CONSTRAINT agent_versions_environment_version_fk
					FOREIGN KEY (environment_version_id) REFERENCES environment_versions(id)
			`).Error; err != nil {
				return fmt.Errorf("add agent version constraints: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE agents
				ADD CONSTRAINT agents_project_fk FOREIGN KEY (project_id) REFERENCES projects(id),
				ADD CONSTRAINT agents_project_name_unique UNIQUE (project_id, name),
				ADD CONSTRAINT agents_current_version_fk
					FOREIGN KEY (id, current_version_id) REFERENCES agent_versions(agent_id, id)
			`).Error; err != nil {
				return fmt.Errorf("add agent constraints: %w", err)
			}
			return nil
		},
	}
}
