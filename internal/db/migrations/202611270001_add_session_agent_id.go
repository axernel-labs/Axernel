package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addSessionAgentID() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611270001_add_session_agent_id",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE sessions
				ADD COLUMN agent_id UUID
			`).Error; err != nil {
				return fmt.Errorf("add session agent id: %w", err)
			}

			if err := tx.Exec(`
				UPDATE sessions
				SET agent_id = agent_versions.agent_id
				FROM agent_versions
				WHERE agent_versions.id = sessions.agent_version_id
			`).Error; err != nil {
				return fmt.Errorf("backfill session agent id: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE sessions
				ALTER COLUMN agent_id SET NOT NULL,
				ADD CONSTRAINT sessions_agent_version_of_agent_fk
					FOREIGN KEY (agent_id, agent_version_id) REFERENCES agent_versions(agent_id, id)
			`).Error; err != nil {
				return fmt.Errorf("require session agent id: %w", err)
			}

			return nil
		},
	}
}
