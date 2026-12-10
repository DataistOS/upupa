// upupa_backend/internal/features/collections/fields/select_test.go
package fields

import "testing"

func TestSelectFieldValidator_Validate(t *testing.T) {
	reqValidator := SelectFieldValidator{
		Field: SchemaField{
			Name:     "status",
			Type:     FieldTypeSelect,
			Required: true,
			Options:  map[string]any{"values": []any{"draft", "published"}},
		},
	}
	if err := reqValidator.Validate(nil); err == nil {
		t.Fatal("expected error for required select with nil value")
	}
	if err := reqValidator.Validate("draft"); err != nil {
		t.Fatalf("expected allowed value 'draft' to pass, got %v", err)
	}
	if err := reqValidator.Validate("archived"); err == nil {
		t.Fatal("expected disallowed value 'archived' to fail")
	}

	multiValidator := SelectFieldValidator{
		Field: SchemaField{
			Name:     "roles",
			Type:     FieldTypeSelect,
			Required: false,
			Options: map[string]any{
				"maxSelect": float64(2),
				"values":    []any{"admin", "editor", "viewer"},
			},
		},
	}
	if err := multiValidator.Validate("admin"); err == nil {
		t.Fatal("expected error when single string is passed with maxSelect > 1")
	}
	if err := multiValidator.Validate([]any{"admin", "editor", "viewer"}); err == nil {
		t.Fatal("expected error when selected count exceeds maxSelect")
	}
	if err := multiValidator.Validate([]any{"admin", "guest"}); err == nil {
		t.Fatal("expected error for disallowed option 'guest'")
	}
	if err := multiValidator.Validate([]any{"admin", "editor"}); err != nil {
		t.Fatalf("expected valid options slice to pass, got %v", err)
	}
}
