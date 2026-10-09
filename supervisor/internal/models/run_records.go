package models

// RunEventRow pairs a saved event with its database replay cursor.
type RunEventRow struct {
	ID     int64
	Record RunnerEventRecord
}

// RunAuditRow pairs a saved audit record with its database replay cursor.
type RunAuditRow struct {
	ID     int64
	Record RunnerAuditRecord
}
