// upupa_backend/internal/features/collections/fields/bool_test.go
package fields

import "testing"

func TestBoolFieldValidator_Validate(t *testing.T) {
	optional := BoolFieldValidator{
		Field: SchemaField{Name: "is_active", Type: FieldTypeBool, Required: false},
	}
	if err := optional.Validate(nil); err != nil {
		t.Fatalf("expected nil for optional bool with nil value, got %v", err)
	}

	required := BoolFieldValidator{
		Field: SchemaField{Name: "is_active", Type: FieldTypeBool, Required: true},
	}
	if err := required.Validate(nil); err == nil {
		t.Fatal("expected error for required bool with nil value")
	}

	for _, invalid := range []any{"true", 1, 0} {
		if err := optional.Validate(invalid); err == nil {
			t.Fatalf("expected error for non-bool value %#v", invalid)
		}
	}

	for _, valid := range []bool{true, false} {
		if err := optional.Validate(valid); err != nil {
			t.Fatalf("expected nil for valid bool %v, got %v", valid, err)
		}
	}
}
