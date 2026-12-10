// upupa_backend/internal/features/collections/fields/text_test.go
package fields

import "testing"

func TestTextFieldValidator_Validate(t *testing.T) {
	reqValidator := TextFieldValidator{
		Field: SchemaField{Name: "title", Type: FieldTypeText, Required: true},
	}
	if err := reqValidator.Validate(nil); err == nil {
		t.Fatal("expected error for required text with nil value")
	}
	if err := reqValidator.Validate(""); err == nil {
		t.Fatal("expected error for required text with empty string")
	}

	boundedValidator := TextFieldValidator{
		Field: SchemaField{
			Name:     "username",
			Type:     FieldTypeText,
			Required: false,
			Options: map[string]any{
				"min":     float64(3),
				"max":     float64(8),
				"pattern": `^[a-z0-9_]+$`,
			},
		},
	}
	if err := boundedValidator.Validate(""); err != nil {
		t.Fatalf("expected empty string to pass when Required=false, got %v", err)
	}
	if err := boundedValidator.Validate(123); err == nil {
		t.Fatal("expected error for non-string text value")
	}
	if err := boundedValidator.Validate("ab"); err == nil {
		t.Fatal("expected error for string shorter than min")
	}
	if err := boundedValidator.Validate("verylongusername"); err == nil {
		t.Fatal("expected error for string longer than max")
	}
	if err := boundedValidator.Validate("Invalid-Name"); err == nil {
		t.Fatal("expected error for string not matching pattern")
	}
	if err := boundedValidator.Validate("upupa_01"); err != nil {
		t.Fatalf("expected valid username 'upupa_01' to pass, got %v", err)
	}

	emailValidator := TextFieldValidator{
		Field: SchemaField{Name: "email", Type: FieldTypeEmail, Required: true},
	}
	if err := emailValidator.Validate("not-an-email"); err == nil {
		t.Fatal("expected error for email missing '@'")
	}
	if err := emailValidator.Validate("user@upupa.local"); err != nil {
		t.Fatalf("expected valid email to pass, got %v", err)
	}
}
