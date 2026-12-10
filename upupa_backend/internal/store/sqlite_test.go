// upupa_backend/internal/store/sqlite_test.go
package store

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"upupa_backend/pkg/models"
)

func newTestSQLiteStore(t *testing.T) *SQLiteStore {
	t.Helper()
	st, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore failed: %v", err)
	}
	t.Cleanup(func() {
		_ = st.DB().Close()
	})
	if err := st.InitSchema(); err != nil {
		t.Fatalf("InitSchema failed: %v", err)
	}
	return st
}

func TestSQLiteStore_CollectionsCRUD(t *testing.T) {
	st := newTestSQLiteStore(t)
	now := time.Now().UTC()

	col := models.Collection{
		ID:      "col_articles",
		Name:    "articles",
		Type:    models.CollectionTypeBase,
		System:  false,
		Schema:  []models.Field{{Name: "title", Type: "text"}},
		Created: now,
		Updated: now,
	}

	created, err := st.CreateCollection(col)
	if err != nil {
		t.Fatalf("CreateCollection failed: %v", err)
	}
	if created.Name != "articles" {
		t.Fatalf("expected collection name 'articles', got %q", created.Name)
	}

	got, err := st.GetByName("articles")
	if err != nil {
		t.Fatalf("GetByName failed: %v", err)
	}
	if got.ID != "col_articles" {
		t.Fatalf("expected ID 'col_articles', got %q", got.ID)
	}

	all, err := st.GetAll()
	if err != nil {
		t.Fatalf("GetAll failed: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("expected 1 collection, got %d", len(all))
	}

	got.Name = "articles_renamed"
	updated, err := st.UpdateCollection(*got)
	if err != nil {
		t.Fatalf("UpdateCollection failed: %v", err)
	}
	if updated.Name != "articles_renamed" {
		t.Fatalf("expected updated name 'articles_renamed', got %q", updated.Name)
	}

	if err := st.DeleteCollection("articles_renamed"); err != nil {
		t.Fatalf("DeleteCollection failed: %v", err)
	}

	_, err = st.GetByName("articles_renamed")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows after delete, got %v", err)
	}

	err = st.DeleteCollection("does_not_exist")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows when deleting missing collection, got %v", err)
	}
}

func TestSQLiteStore_RecordsCRUD(t *testing.T) {
	st := newTestSQLiteStore(t)
	now := time.Now().UTC()

	_, err := st.CreateCollection(models.Collection{
		ID:      "col_posts",
		Name:    "posts",
		Type:    models.CollectionTypeBase,
		Created: now,
		Updated: now,
	})
	if err != nil {
		t.Fatalf("CreateCollection failed: %v", err)
	}

	rec := models.Record{
		ID:           "rec_101",
		CollectionID: "col_posts",
		Data:         map[string]interface{}{"title": "First Post", "views": float64(15)},
		Created:      now,
		Updated:      now,
	}

	if _, err := st.CreateRecord(rec); err != nil {
		t.Fatalf("CreateRecord failed: %v", err)
	}

	fetched, err := st.GetByID("col_posts", "rec_101")
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if fetched.Data["title"] != "First Post" {
		t.Fatalf("expected title 'First Post', got %#v", fetched.Data["title"])
	}

	fetched.Data["title"] = "Updated Post"
	if err := st.Update(*fetched); err != nil {
		t.Fatalf("Update record failed: %v", err)
	}

	afterUpdate, err := st.GetByID("col_posts", "rec_101")
	if err != nil {
		t.Fatalf("GetByID after update failed: %v", err)
	}
	if afterUpdate.Data["title"] != "Updated Post" {
		t.Fatalf("expected title 'Updated Post', got %#v", afterUpdate.Data["title"])
	}

	if err := st.DeleteRecord("col_posts", "rec_101"); err != nil {
		t.Fatalf("DeleteRecord failed: %v", err)
	}

	_, err = st.GetByID("col_posts", "rec_101")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows after DeleteRecord, got %v", err)
	}
}

func TestSQLiteStore_UsersRegisterAndLookup(t *testing.T) {
	st := newTestSQLiteStore(t)
	now := time.Now().UTC()

	if _, err := st.Register("alice@example.com", "hashed_pw"); err == nil {
		t.Fatal("expected error when users collection does not exist")
	}

	_, err := st.CreateCollection(models.Collection{
		ID:      "col_users",
		Name:    "users",
		Type:    models.CollectionTypeBase,
		Created: now,
		Updated: now,
	})
	if err != nil {
		t.Fatalf("CreateCollection users failed: %v", err)
	}

	createdUser, err := st.Register("alice@example.com", "hashed_pw")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if createdUser.Email != "alice@example.com" || createdUser.PasswordHash != "" {
		t.Fatalf("unexpected registered user payload: %+v", createdUser)
	}

	if _, err := st.Register("alice@example.com", "other_pw"); err == nil {
		t.Fatal("expected error on duplicate user email")
	}

	byEmail, err := st.GetByEmail("alice@example.com")
	if err != nil {
		t.Fatalf("GetByEmail failed: %v", err)
	}
	if byEmail.ID != createdUser.ID || byEmail.PasswordHash != "hashed_pw" {
		t.Fatalf("unexpected user from GetByEmail: %+v", byEmail)
	}

	byID, err := st.GetUserByID(createdUser.ID)
	if err != nil {
		t.Fatalf("GetUserByID failed: %v", err)
	}
	if byID.Email != "alice@example.com" {
		t.Fatalf("expected email 'alice@example.com', got %q", byID.Email)
	}
}
