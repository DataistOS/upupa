// upupa_backend/internal/features/collections/fields/relation_test.go
package fields

import "testing"

func TestRelationFieldValidator_Validate(t *testing.T) {
	reqValidator := RelationFieldValidator{
		Field: SchemaField{Name: "author", Type: FieldTypeRelation, Required: true},
	}
	if err := reqValidator.Validate(nil); err == nil {
		t.Fatal("expected error for required relation with nil value")
	}
	if err := reqValidator.Validate(""); err == nil {
		t.Fatal("expected error for required relation with empty string")
	}
	if err := reqValidator.Validate("rec_123"); err != nil {
		t.Fatalf("expected valid single relation ID to pass, got %v", err)
	}

	multiValidator := RelationFieldValidator{
		Field: SchemaField{
			Name:     "tags",
			Type:     FieldTypeRelation,
			Required: false,
			Options:  map[string]any{"maxSelect": float64(2)},
		},
	}
	if err := multiValidator.Validate("single_id"); err == nil {
		t.Fatal("expected error when single string is passed with maxSelect > 1")
	}
	if err := multiValidator.Validate([]any{"id1", "id2", "id3"}); err == nil {
		t.Fatal("expected error when relation count exceeds maxSelect")
	}
	if err := multiValidator.Validate([]any{"id1", 999}); err == nil {
		t.Fatal("expected error for non-string ID inside relation slice")
	}
	if err := multiValidator.Validate([]any{"id1", "id2"}); err != nil {
		t.Fatalf("expected valid relation slice to pass, got %v", err)
	}
}
