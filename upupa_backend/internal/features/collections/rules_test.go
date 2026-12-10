// upupa_backend/internal/features/collections/rules_test.go
package collections

import (
	"strings"
	"testing"

	"upupa_backend/pkg/models"
)

func TestCheckCollectionRule_NoMatchingOrDisabledRule(t *testing.T) {
	col := models.Collection{
		Name: "posts",
		Rules: []models.Rule{
			{
				Type:      "list",
				Condition: `@request.auth.id != ""`,
				Enabled:   false,
			},
		},
	}

	if err := CheckCollectionRule(col, "list", false); err != nil {
		t.Fatalf("expected disabled rule to allow access, got error: %v", err)
	}

	if err := CheckCollectionRule(col, "create", false); err != nil {
		t.Fatalf("expected missing rule type to allow access, got error: %v", err)
	}
}

func TestCheckCollectionRule_EmptyOrTrueCondition(t *testing.T) {
	col := models.Collection{
		Name: "posts",
		Rules: []models.Rule{
			{
				Type:      "list",
				Condition: "   ",
				Enabled:   true,
			},
			{
				Type:      "view",
				Condition: "true",
				Enabled:   true,
			},
		},
	}

	if err := CheckCollectionRule(col, "LIST", false); err != nil {
		t.Fatalf("expected blank condition to allow unauthenticated access, got: %v", err)
	}

	if err := CheckCollectionRule(col, "View", false); err != nil {
		t.Fatalf("expected 'true' condition to allow unauthenticated access, got: %v", err)
	}
}

func TestCheckCollectionRule_AuthRequirement(t *testing.T) {
	col := models.Collection{
		Name: "posts",
		Rules: []models.Rule{
			{
				Type:      "create",
				Condition: `@request.auth.id != ""`,
				Enabled:   true,
			},
		},
	}

	err := CheckCollectionRule(col, "create", false)
	if err == nil {
		t.Fatalf("expected error when unauthenticated user triggers @request.auth.id rule")
	}
	if !strings.Contains(err.Error(), "access denied") || !strings.Contains(err.Error(), "create") {
		t.Fatalf("unexpected error message: %v", err)
	}

	if err := CheckCollectionRule(col, "create", true); err != nil {
		t.Fatalf("expected authenticated user to pass @request.auth.id rule, got: %v", err)
	}
}

func TestCheckCollectionRule_OtherConditionsAllowByDefault(t *testing.T) {
	col := models.Collection{
		Name: "posts",
		Rules: []models.Rule{
			{
				Type:      "update",
				Condition: "status == 'published'",
				Enabled:   true,
			},
		},
	}

	if err := CheckCollectionRule(col, "update", false); err != nil {
		t.Fatalf("expected non-auth condition to pass in current implementation, got: %v", err)
	}
}
