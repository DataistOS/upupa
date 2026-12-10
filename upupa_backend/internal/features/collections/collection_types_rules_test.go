// upupa_backend/internal/features/collections/collection_types_rules_test.go
package collections

import (
	"testing"

	"upupa_backend/pkg/models"
)

func TestCollectionTypes_NormalizeValidateDefaultsAndWritable(t *testing.T) {
	if got := NormalizeCollectionType("  AUTH "); got != models.CollectionTypeAuth {
		t.Fatalf("expected 'auth', got %q", got)
	}
	if got := NormalizeCollectionType(""); got != models.CollectionTypeBase {
		t.Fatalf("expected 'base' for empty string, got %q", got)
	}

	if err := ValidateCollectionType("view"); err != nil {
		t.Fatalf("expected valid collection type 'view', got %v", err)
	}
	if err := ValidateCollectionType("invalid_type"); err == nil {
		t.Fatal("expected error for invalid collection type")
	}

	authCol := models.Collection{
		Name: "users",
		Type: "auth",
	}
	if err := ApplyCollectionTypeDefaults(&authCol); err != nil {
		t.Fatalf("ApplyCollectionTypeDefaults auth failed: %v", err)
	}
	var hasEmail, hasPass bool
	for _, f := range authCol.Schema {
		if f.Name == "email" && f.Required {
			hasEmail = true
		}
		if f.Name == "passwordHash" && f.Required {
			hasPass = true
		}
	}
	if !hasEmail || !hasPass {
		t.Fatalf("expected required email and passwordHash fields on auth collection, got %+v", authCol.Schema)
	}

	viewCol := models.Collection{
		Name:    "active_posts",
		Type:    "view",
		Indexes: []models.Index{{Name: "idx_1", Fields: []string{"id"}}},
	}
	if err := ApplyCollectionTypeDefaults(&viewCol); err != nil {
		t.Fatalf("ApplyCollectionTypeDefaults view failed: %v", err)
	}
	if len(viewCol.Indexes) != 0 {
		t.Fatalf("expected view collection indexes to be cleared, got %+v", viewCol.Indexes)
	}
	if err := EnsureWritableCollection(viewCol); err == nil {
		t.Fatal("expected view collection to be rejected by EnsureWritableCollection")
	}
	if err := EnsureWritableCollection(authCol); err != nil {
		t.Fatalf("expected auth collection to be writable, got %v", err)
	}
}

func TestCheckCollectionRule(t *testing.T) {
	col := models.Collection{
		Name: "posts",
		Rules: []models.Rule{
			{Type: "list", Enabled: true, Condition: "true"},
			{Type: "create", Enabled: true, Condition: "@request.auth.id != ''"},
			{Type: "delete", Enabled: false, Condition: "@request.auth.id != ''"},
		},
	}

	if err := CheckCollectionRule(col, "list", false); err != nil {
		t.Fatalf("expected list rule with condition 'true' to pass: %v", err)
	}
	if err := CheckCollectionRule(col, "create", false); err == nil {
		t.Fatal("expected create rule with @request.auth.id to fail when unauthenticated")
	}
	if err := CheckCollectionRule(col, "create", true); err != nil {
		t.Fatalf("expected create rule with @request.auth.id to pass when authenticated: %v", err)
	}
	if err := CheckCollectionRule(col, "delete", false); err != nil {
		t.Fatalf("expected disabled rule to be ignored: %v", err)
	}
	if err := CheckCollectionRule(col, "view", false); err != nil {
		t.Fatalf("expected missing rule type to default to allowed: %v", err)
	}
}
