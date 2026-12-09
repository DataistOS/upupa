// upupa_backend/internal/features/migrations/types.go
package migrations

import "time"

type MigrationRecord struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Hash      string    `json:"hash"`
	AppliedAt time.Time `json:"appliedAt"`
}

type ApplyReport struct {
	Applied []string `json:"applied"`
	Skipped []string `json:"skipped"`
}
