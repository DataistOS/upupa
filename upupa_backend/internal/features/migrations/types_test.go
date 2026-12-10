// upupa_backend/internal/features/migrations/types_test.go
package migrations

import (
	"encoding/json"
	"testing"
	"time"
)

func TestMigrationTypes_JSONRoundTrip(t *testing.T) {
	appliedAt := time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)

	rec := MigrationRecord{
		ID:        "mig_001",
		Name:      "001_initial_schema.sql",
		Hash:      "abc123def456",
		AppliedAt: appliedAt,
	}

	rawRec, err := json.Marshal(rec)
	if err != nil {
		t.Fatalf("json.Marshal MigrationRecord failed: %v", err)
	}

	var decodedRec MigrationRecord
	if err := json.Unmarshal(rawRec, &decodedRec); err != nil {
		t.Fatalf("json.Unmarshal MigrationRecord failed: %v", err)
	}

	if decodedRec.ID != rec.ID ||
		decodedRec.Name != rec.Name ||
		decodedRec.Hash != rec.Hash ||
		!decodedRec.AppliedAt.Equal(rec.AppliedAt) {
		t.Fatalf("MigrationRecord mismatch: got %+v, want %+v", decodedRec, rec)
	}

	report := ApplyReport{
		Applied: []string{"001_initial_schema.sql", "002_seed_roles.json"},
		Skipped: []string{"000_base.sql"},
	}

	rawReport, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("json.Marshal ApplyReport failed: %v", err)
	}

	var decodedReport ApplyReport
	if err := json.Unmarshal(rawReport, &decodedReport); err != nil {
		t.Fatalf("json.Unmarshal ApplyReport failed: %v", err)
	}

	if len(decodedReport.Applied) != 2 ||
		decodedReport.Applied[0] != "001_initial_schema.sql" ||
		decodedReport.Applied[1] != "002_seed_roles.json" ||
		len(decodedReport.Skipped) != 1 ||
		decodedReport.Skipped[0] != "000_base.sql" {
		t.Fatalf("ApplyReport mismatch: got %+v, want %+v", decodedReport, report)
	}
}
