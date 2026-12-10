// upupa_backend/internal/features/collections/fields/field_test.go
package fields

import "testing"

func TestSchemaField_ConstantsAndStruct(t *testing.T) {
	sf := SchemaField{
		ID:       "fld_1",
		Name:     "title",
		Type:     FieldTypeText,
		Required: true,
		Options:  map[string]any{"min": 3},
	}

	if sf.ID != "fld_1" || sf.Name != "title" || sf.Type != "text" || !sf.Required {
		t.Fatalf("unexpected SchemaField values: %+v", sf)
	}
	if sf.Options["min"] != 3 {
		t.Fatalf("expected Option min=3, got %#v", sf.Options["min"])
	}
}
