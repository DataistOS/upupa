// upupa_backend/internal/features/migrations/runner.go
package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type StepExecutor func(ctx context.Context, fileName string, raw []byte) error

type Runner struct {
	db  *sql.DB
	dir string
}

func NewRunner(db *sql.DB, dir string) *Runner {
	return &Runner{db: db, dir: dir}
}

func (r *Runner) EnsureTable(ctx context.Context) error {
	const query = `
	CREATE TABLE IF NOT EXISTS _migrations (
		id TEXT PRIMARY KEY,
		name TEXT UNIQUE NOT NULL,
		hash TEXT NOT NULL,
		applied_at DATETIME NOT NULL
	);`
	_, err := r.db.ExecContext(ctx, query)
	return err
}

func computeHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (r *Runner) isApplied(ctx context.Context, name string) (string, bool, error) {
	var hash string
	err := r.db.QueryRowContext(ctx, `SELECT hash FROM _migrations WHERE name = ?`, name).Scan(&hash)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return hash, true, nil
}

func (r *Runner) recordApplied(ctx context.Context, name, hash string) error {
	id := fmt.Sprintf("mig_%d", time.Now().UnixNano())
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO _migrations (id, name, hash, applied_at) VALUES (?, ?, ?, ?)`,
		id, name, hash, time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

func (r *Runner) loadMigrationFiles() ([]string, error) {
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create migrations dir '%s': %w", r.dir, err)
	}

	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations dir '%s': %w", r.dir, err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(entry.Name(), ".sql") || strings.HasSuffix(entry.Name(), ".json") {
			files = append(files, entry.Name())
		}
	}

	sort.Strings(files)
	return files, nil
}

func (r *Runner) executeSQLFile(ctx context.Context, raw []byte) error {
	sqlText := strings.TrimSpace(string(raw))
	if sqlText == "" {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin migration tx: %w", err)
	}

	if _, err := tx.ExecContext(ctx, sqlText); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("failed executing sql migration: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed committing migration tx: %w", err)
	}
	return nil
}

func (r *Runner) ApplyPending(ctx context.Context, jsonExecutor StepExecutor) (*ApplyReport, error) {
	if err := r.EnsureTable(ctx); err != nil {
		return nil, fmt.Errorf("failed to ensure _migrations table: %w", err)
	}

	files, err := r.loadMigrationFiles()
	if err != nil {
		return nil, err
	}

	report := &ApplyReport{
		Applied: []string{},
		Skipped: []string{},
	}

	for _, fileName := range files {
		fullPath := filepath.Join(r.dir, fileName)
		raw, err := os.ReadFile(fullPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read migration file '%s': %w", fileName, err)
		}

		hash := computeHash(raw)
		existingHash, applied, err := r.isApplied(ctx, fileName)
		if err != nil {
			return nil, fmt.Errorf("failed to check migration status for '%s': %w", fileName, err)
		}

		if applied {
			if existingHash != hash {
				return nil, fmt.Errorf("checksum mismatch for applied migration '%s'", fileName)
			}
			report.Skipped = append(report.Skipped, fileName)
			continue
		}

		switch {
		case strings.HasSuffix(fileName, ".sql"):
			if err := r.executeSQLFile(ctx, raw); err != nil {
				return nil, fmt.Errorf("migration '%s' failed: %w", fileName, err)
			}
		case strings.HasSuffix(fileName, ".json"):
			if jsonExecutor == nil {
				return nil, fmt.Errorf("no executor configured for json migration '%s'", fileName)
			}
			if err := jsonExecutor(ctx, fileName, raw); err != nil {
				return nil, fmt.Errorf("migration '%s' failed: %w", fileName, err)
			}
		}

		if err := r.recordApplied(ctx, fileName, hash); err != nil {
			return nil, fmt.Errorf("failed recording applied migration '%s': %w", fileName, err)
		}
		report.Applied = append(report.Applied, fileName)
	}

	return report, nil
}
