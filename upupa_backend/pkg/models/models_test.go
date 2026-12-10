// upupa_backend/pkg/models/models_test.go
package models

import (
	"encoding/hex"
	"testing"
)

func TestUserSafeUserDoesNotMutateOriginal(t *testing.T) {
	orig := User{
		ID:           "usr_1",
		Email:        "admin@upupa.local",
		PasswordHash: "$2a$10$secret_hash",
		IsAdmin:      true,
	}

	safe := orig.SafeUser()
	if safe.PasswordHash != "" {
		t.Fatalf("expected SafeUser PasswordHash to be empty, got %q", safe.PasswordHash)
	}
	if safe.Email != orig.Email || safe.ID != orig.ID || safe.IsAdmin != orig.IsAdmin {
		t.Fatalf("expected SafeUser fields to match original, got %+v vs %+v", safe, orig)
	}
	if orig.PasswordHash == "" {
		t.Fatal("expected original User PasswordHash to remain intact")
	}
}

func TestNewID(t *testing.T) {
	id1 := NewID()
	id2 := NewID()

	if len(id1) != 12 {
		t.Fatalf("expected 12-char hex ID, got %q (len=%d)", id1, len(id1))
	}
	if _, err := hex.DecodeString(id1); err != nil {
		t.Fatalf("expected valid hex string, got %q: %v", id1, err)
	}
	if id1 == id2 {
		t.Fatalf("expected distinct IDs from consecutive NewID calls, got %q", id1)
	}
}

func TestSlugify(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{input: "Blog Posts", want: "blog-posts"},
		{input: "User_Accounts", want: "user_accounts"},
		{input: "Already-Slug", want: "already-slug"},
		{input: "", want: ""},
	}

	for _, tc := range cases {
		got := Slugify(tc.input)
		if got != tc.want {
			t.Errorf("Slugify(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
