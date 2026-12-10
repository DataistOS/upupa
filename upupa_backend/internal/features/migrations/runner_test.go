// upupa_backend/internal/features/migrations/runner_test.go
package migrations

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func openMigrationTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

func TestRunner_ApplyPendingSQLAndJSONAndSkip(t *testing.T) {
	db := openMigrationTestDB(t)
	dir := t.TempDir()

	sqlFile := filepath.Join(dir, "001_init.sql")
	if err := os.WriteFile(sqlFile, []byte(`CREATE TABLE items (id TEXT PRIMARY KEY, title TEXT);`), 0o644); err != nil {
		t.Fatalf("write sql migration failed: %v", err)
	}

	jsonFile := filepath.Join(dir, "002_seed.json")
	if err := os.WriteFile(jsonFile, []byte(`{"collections":[]}`), 0o644); err != nil {
		t.Fatalf("write json migration failed: %v", err)
	}

	runner := NewRunner(db, dir)
	ctx := context.Background()

	jsonCalled := false
	report, err := runner.ApplyPending(ctx, func(_ context.Context, fileName string, raw []byte) error {
		jsonCalled = true
		if fileName != "002_seed.json" || len(raw) == 0 {
			t.Fatalf("unexpected json executor args: file=%s len=%d", fileName, len(raw))
		}
		_, execErr := db.Exec(`INSERT INTO items (id, title) VALUES ('1', 'from-json')`)
		return execErr
	})
	if err != nil {
		t.Fatalf("ApplyPending failed: %v", err)
	}
	if !jsonCalled {
		t.Fatal("expected jsonExecutor to be called for 002_seed.json")
	}
	if len(report.Applied) != 2 || len(report.Skipped) != 0 {
		t.Fatalf("unexpected report on first run: %+v", report)
	}

	report2, err := runner.ApplyPending(ctx, nil)
	if err != nil {
		t.Fatalf("second ApplyPending failed: %v", err)
	}
	if len(report2.Applied) != 0 || len(report2.Skipped) != 2 {
		t.Fatalf("unexpected report on second run: %+v", report2)
	}
}

func TestRunner_ChecksumMismatchAndMissingJSONExecutor(t *testing.T) {
	db := openMigrationTestDB(t)
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "001_bundle.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatalf("write json failed: %v", err)
	}
	runner := NewRunner(db, dir)
	ctx := context.Background()

	if _, err := runner.ApplyPending(ctx, nil); err == nil {
		t.Fatal("expected error when jsonExecutor is nil for .json migration")
	}

	sqlPath := filepath.Join(dir, "000_base.sql")
	if err := os.WriteFile(sqlPath, []byte(`CREATE TABLE t1 (id INT);`), 0o644); err != nil {
		t.Fatalf("write sql failed: %v", err)
	}
	if _, err := runner.ApplyPending(ctx, func(_ context.Context, _ string, _ []byte) error { return nil }); err != nil {
		t.Fatalf("initial ApplyPending failed: %v", err)
	}

	if err := os.WriteFile(sqlPath, []byte(`CREATE TABLE t2 (id INT);`), 0o644); err != nil {
		t.Fatalf("overwrite sql failed: %v", err)
	}
	if _, err := runner.ApplyPending(ctx, func(_ context.Context, _ string, _ []byte) error { return nil }); err == nil {
		t.Fatal("expected checksum mismatch error after modifying applied migration file")
	}
}
