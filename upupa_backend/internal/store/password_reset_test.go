// upupa_backend/internal/store/password_reset_test.go
package store

import (
	"testing"
	"time"

	"upupa_backend/pkg/models"
)

func TestSQLiteStore_PasswordResetFlowAndExpiry(t *testing.T) {
	st := newTestSQLiteStore(t)
	if err := st.InitPasswordResetTable(); err != nil {
		t.Fatalf("InitPasswordResetTable failed: %v", err)
	}

	now := time.Now().UTC()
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

	user, err := st.Register("reset@example.com", "old_hash")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	if err := st.CreatePasswordResetToken("reset@example.com", "tok_old", now.Add(15*time.Minute)); err != nil {
		t.Fatalf("CreatePasswordResetToken old failed: %v", err)
	}
	if err := st.CreatePasswordResetToken("reset@example.com", "tok_valid", now.Add(15*time.Minute)); err != nil {
		t.Fatalf("CreatePasswordResetToken valid failed: %v", err)
	}

	if _, err := st.GetEmailByToken("tok_old"); err == nil {
		t.Fatal("expected replaced old token to be rejected")
	}

	email, err := st.GetEmailByToken("tok_valid")
	if err != nil {
		t.Fatalf("GetEmailByToken valid failed: %v", err)
	}
	if email != "reset@example.com" {
		t.Fatalf("expected reset@example.com, got %q", email)
	}

	if err := st.UpdateUserPassword("reset@example.com", "new_hash"); err != nil {
		t.Fatalf("UpdateUserPassword failed: %v", err)
	}
	updatedUser, err := st.GetUserByID(user.ID)
	if err != nil {
		t.Fatalf("GetUserByID failed: %v", err)
	}
	if updatedUser.PasswordHash != "new_hash" {
		t.Fatalf("expected passwordHash 'new_hash', got %q", updatedUser.PasswordHash)
	}

	if err := st.DeletePasswordResetToken("tok_valid"); err != nil {
		t.Fatalf("DeletePasswordResetToken failed: %v", err)
	}
	if _, err := st.GetEmailByToken("tok_valid"); err == nil {
		t.Fatal("expected deleted token to be rejected")
	}

	if err := st.CreatePasswordResetToken("reset@example.com", "tok_expired", now.Add(-1*time.Minute)); err != nil {
		t.Fatalf("CreatePasswordResetToken expired failed: %v", err)
	}
	if _, err := st.GetEmailByToken("tok_expired"); err == nil {
		t.Fatal("expected expired token to fail validation")
	}
}
