package runnerprocess

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

func readAudit(ctx context.Context, runID string, runAttempt int, input io.Reader, records stores.RunAuditStore) error {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64*1024), models.RunnerRecordMaxBytes+2)
	nextSequence := uint64(1)
	for scanner.Scan() {
		if len(scanner.Bytes()) > models.RunnerRecordMaxBytes {
			return fmt.Errorf("runner audit record exceeds %d bytes", models.RunnerRecordMaxBytes)
		}
		var record models.RunnerAuditRecord
		decoder := json.NewDecoder(bytes.NewReader(scanner.Bytes()))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&record); err != nil {
			return fmt.Errorf("decode runner audit record %d: %w", nextSequence, err)
		}
		if record.AuditVersion != models.RunnerAuditVersion || record.RunID != runID || record.RunAttempt != runAttempt ||
			record.Sequence != nextSequence || record.Timestamp.IsZero() {
			return fmt.Errorf("invalid runner audit record at sequence %d", nextSequence)
		}
		if err := records.AppendAudit(ctx, record); err != nil {
			return fmt.Errorf("save runner audit record %d: %w", nextSequence, err)
		}
		nextSequence++
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read runner audit records: %w", err)
	}
	return nil
}
