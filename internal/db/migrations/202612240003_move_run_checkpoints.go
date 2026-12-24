package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func moveRunCheckpoints() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202612240003_move_run_checkpoints",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				INSERT INTO run_checkpoints (run_id, session_id, storage_key, runner_session_id, size_bytes, created_at)
				SELECT r.id, r.session_id,
					NULLIF(r.status->'checkpoint'->>'storageKey', ''),
					NULLIF(r.status->'checkpoint'->>'runnerSessionId', ''),
					(r.status->'checkpoint'->>'sizeBytes')::bigint,
					r.created_at
				FROM runs r
				WHERE r.status->'conditions' @> '[{"type":"CheckpointPublished","status":"True"}]'::jsonb
			`).Error; err != nil {
				return fmt.Errorf("copy published run checkpoints: %w", err)
			}

			// Publication and updating the session used to be separate commits.
			if err := tx.Exec(`
				WITH latest AS (
					SELECT DISTINCT ON (r.session_id) r.session_id, r.id
					FROM runs r JOIN run_checkpoints c ON c.run_id = r.id
					ORDER BY r.session_id, r.created_at DESC, r.id DESC
				)
				UPDATE sessions s
				SET status = jsonb_set(s.status, '{latestCheckpointRunId}', to_jsonb(latest.id))
				FROM latest
				WHERE s.id = latest.session_id
				  AND s.status->>'latestCheckpointRunId' IS DISTINCT FROM latest.id::text
			`).Error; err != nil {
				return fmt.Errorf("recover latest session checkpoints: %w", err)
			}

			// A restored sandbox may still be waiting for its first assignment.
			if err := tx.Exec(`
				UPDATE sessions s
				SET status = jsonb_set(s.status, '{runnerSessionId}', to_jsonb(c.runner_session_id))
				FROM compute_instances i JOIN run_checkpoints c ON c.run_id = i.checkpoint_run_id
				WHERE s.id = i.session_id AND c.session_id = s.id
				  AND s.status->>'currentComputeInstanceId' = i.id::text
				  AND s.status->>'runnerSessionId' IS NULL
				  AND i.status->>'restoredCheckpointRunId' = c.run_id::text
				  AND i.status->'conditions' @> '[{"type":"CheckpointRestored","status":"True"}]'::jsonb
			`).Error; err != nil {
				return fmt.Errorf("recover restored runner session IDs: %w", err)
			}

			if err := tx.Exec(`
				UPDATE runs r SET status = r.status - 'checkpoint'
				FROM run_checkpoints c WHERE r.id = c.run_id
			`).Error; err != nil {
				return fmt.Errorf("remove embedded checkpoints: %w", err)
			}
			return nil
		},
	}
}
