// upupa_backend/internal/features/collections/indexes_test.go
package collections

import (
	"database/sql"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"upupa_backend/pkg/models"
)

func openIndexesTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	_, err = db.Exec(`CREATE TABLE records (
		id TEXT PRIMARY KEY,
		collection_id TEXT NOT NULL,
		data TEXT NOT NULL,
		created DATETIME,
		updated DATETIME
	)`)
	if err != nil {
		t.Fatalf("create records table failed: %v", err)
	}
	return db
}

func TestBuildAndValidateCollectionIndexes(t *testing.T) {
	col := models.Collection{
		ID:     "col-1",
		Name:   "users",
		Schema: []models.Field{{Name: "email", Type: "text"}, {Name: "username", Type: "text"}},
		Indexes: []models.Index{
			{Name: "idx-email", Fields: []string{"email"}, Unique: true},
			{Fields: []string{"username"}, Unique: false},
		},
	}

	if err := ValidateCollectionIndexes(col); err != nil {
		t.Fatalf("expected valid collection indexes, got %v", err)
	}

	if got := BuildIndexName("col-1", col.Indexes[0]); got != "idx_upupa_col_1_idx_email" {
		t.Fatalf("unexpected named index name: %q", got)
	}
	if got := BuildIndexName("col-1", col.Indexes[1]); got != "idx_upupa_col_1_username" {
		t.Fatalf("unexpected unnamed index name: %q", got)
	}

	badSchemaCol := col
	badSchemaCol.Indexes = []models.Index{{Fields: []string{"missing_field"}}}
	if err := ValidateCollectionIndexes(badSchemaCol); err == nil {
		t.Fatal("expected error for field not in collection schema")
	}

	dupFieldCol := col
	dupFieldCol.Indexes = []models.Index{{Fields: []string{"email", "email"}}}
	if err := ValidateCollectionIndexes(dupFieldCol); err == nil {
		t.Fatal("expected error for duplicate field in index")
	}
}

func TestSyncDropAndCheckUniqueIndexes(t *testing.T) {
	db := openIndexesTestDB(t)
	col := models.Collection{
		ID:     "col_users",
		Name:   "users",
		Schema: []models.Field{{Name: "email", Type: "text"}},
		Indexes: []models.Index{
			{Name: "u_email", Fields: []string{"email"}, Unique: true},
		},
	}

	if err := SyncCollectionIndexes(db, col); err != nil {
		t.Fatalf("SyncCollectionIndexes failed: %v", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.Exec(`INSERT INTO records (id, collection_id, data, created, updated) VALUES (?, ?, ?, ?, ?)`,
		"rec_1", col.ID, `{"email":"a@b.com"}`, now, now); err != nil {
		t.Fatalf("insert rec_1 failed: %v", err)
	}

	if err := CheckUniqueIndexes(db, col, map[string]interface{}{"email": "a@b.com"}, ""); err == nil {
		t.Fatal("expected unique index violation for duplicate email")
	}

	if err := CheckUniqueIndexes(db, col, map[string]interface{}{"email": "a@b.com"}, "rec_1"); err != nil {
		t.Fatalf("expected no violation when excluding same record ID, got %v", err)
	}

	if err := CheckUniqueIndexes(db, col, map[string]interface{}{"email": ""}, ""); err != nil {
		t.Fatalf("expected no violation for empty email, got %v", err)
	}

	if err := DropCollectionIndexes(db, col.ID); err != nil {
		t.Fatalf("DropCollectionIndexes failed: %v", err)
	}

	col.Indexes = nil
	if err := SyncCollectionIndexes(db, col); err != nil {
		t.Fatalf("SyncCollectionIndexes with empty indexes failed: %v", err)
	}
}
