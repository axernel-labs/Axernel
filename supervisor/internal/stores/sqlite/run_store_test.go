package sqlite

import (
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

func TestRunStoresTypedStatusAsJSON(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "supervisor.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	rows, err := store.db.QueryContext(ctx, "PRAGMA table_info(runs)")
	if err != nil {
		t.Fatal(err)
	}
	var columns []string
	for rows.Next() {
		var position, required, primaryKey int
		var name, dataType string
		var defaultValue *string
		if err := rows.Scan(&position, &name, &dataType, &required, &defaultValue, &primaryKey); err != nil {
			t.Fatal(err)
		}
		columns = append(columns, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"id", "spec", "status"}; !reflect.DeepEqual(columns, want) {
		t.Fatalf("columns = %v, want %v", columns, want)
	}

	sessionID := "session-1"
	input := models.Run{
		ID: "run-1", Spec: models.RunSpec{},
		Status: models.RunStatus{Phase: models.RunPreparing, SessionID: &sessionID},
	}
	run, created, err := store.Create(ctx, input)
	if err != nil || !created || run.ID != input.ID || !reflect.DeepEqual(run.Status, input.Status) {
		t.Fatalf("assign: run=%+v created=%v err=%v", run, created, err)
	}
	var statusJSON []byte
	if err := store.db.QueryRowContext(ctx, "SELECT status FROM runs WHERE id = ?", "run-1").Scan(&statusJSON); err != nil {
		t.Fatal(err)
	}
	var status models.RunStatus
	if err := json.Unmarshal(statusJSON, &status); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(status, input.Status) {
		t.Fatalf("stored status = %+v", status)
	}

	retry := input
	retry.Status = models.RunStatus{Phase: models.RunPreparing}
	stored, created, err := store.Create(ctx, retry)
	if err != nil || created || stored.ID != input.ID || !reflect.DeepEqual(stored.Status, input.Status) {
		t.Fatalf("retry replaced status: run=%+v created=%v err=%v", stored, created, err)
	}
}
