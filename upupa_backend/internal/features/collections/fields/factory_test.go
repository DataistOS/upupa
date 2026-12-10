// upupa_backend/internal/features/collections/fields/factory_test.go
package fields

import "testing"

func TestNewValidator(t *testing.T) {
	validTypes := []struct {
		fieldType FieldType
		wantType  any
	}{
		{FieldTypeText, &TextFieldValidator{}},
		{FieldTypeEditor, &TextFieldValidator{}},
		{FieldTypeEmail, &TextFieldValidator{}},
		{FieldTypeUrl, &TextFieldValidator{}},
		{FieldTypeNumber, &NumberFieldValidator{}},
		{FieldTypeBool, &BoolFieldValidator{}},
		{FieldTypeDate, &DateFieldValidator{}},
		{FieldTypeAutodate, &DateFieldValidator{}},
		{FieldTypeSelect, &SelectFieldValidator{}},
		{FieldTypeFile, &FileFieldValidator{}},
		{FieldTypeRelation, &RelationFieldValidator{}},
		{FieldTypeJson, &JsonFieldValidator{}},
		{FieldTypeGeoPoint, &GeoPointFieldValidator{}},
	}

	for _, tc := range validTypes {
		v, err := NewValidator(SchemaField{Name: "f", Type: tc.fieldType})
		if err != nil {
			t.Fatalf("NewValidator(%q) unexpected error: %v", tc.fieldType, err)
		}
		if v == nil {
			t.Fatalf("NewValidator(%q) returned nil validator", tc.fieldType)
		}
	}

	if _, err := NewValidator(SchemaField{Name: "f", Type: FieldType("unknown_type")}); err == nil {
		t.Fatal("expected error for unsupported field type")
	}
}
