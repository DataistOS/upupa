// upupa_backend/internal/features/collections/fields/number_test.go
package fields

import "testing"

func TestNumberFieldValidator_Validate(t *testing.T) {
	reqValidator := NumberFieldValidator{
		Field: SchemaField{Name: "quantity", Type: FieldTypeNumber, Required: true},
	}
	if err := reqValidator.Validate(nil); err == nil {
		t.Fatal("expected error for required number field with nil value")
	}

	boundedValidator := NumberFieldValidator{
		Field: SchemaField{
			Name:     "score",
			Type:     FieldTypeNumber,
			Required: false,
			Options: map[string]any{
				"min": float64(0),
				"max": float64(100),
			},
		},
	}
	if err := boundedValidator.Validate(nil); err != nil {
		t.Fatalf("expected nil for optional number field with nil value, got %v", err)
	}

	if err := boundedValidator.Validate("10"); err == nil {
		t.Fatal("expected error for non-number string value")
	}
	if err := boundedValidator.Validate(float64(-1)); err == nil {
		t.Fatal("expected error when value is below min")
	}
	if err := boundedValidator.Validate(float64(101)); err == nil {
		t.Fatal("expected error when value is above max")
	}

	for _, okVal := range []any{float64(50.5), int(0), int64(100)} {
		if err := boundedValidator.Validate(okVal); err != nil {
			t.Fatalf("expected valid number %#v to pass, got %v", okVal, err)
		}
	}
}
