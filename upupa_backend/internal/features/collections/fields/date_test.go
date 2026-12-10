// upupa_backend/internal/features/collections/fields/date_test.go
package fields

import "testing"

func TestDateFieldValidator_Validate(t *testing.T) {
	reqValidator := DateFieldValidator{
		Field: SchemaField{Name: "published_at", Type: FieldTypeDate, Required: true},
	}
	if err := reqValidator.Validate(nil); err == nil {
		t.Fatal("expected error for required date with nil value")
	}

	optValidator := DateFieldValidator{
		Field: SchemaField{
			Name:     "event_date",
			Type:     FieldTypeDate,
			Required: false,
			Options: map[string]any{
				"min": "2026-01-01",
				"max": "2026-12-31",
			},
		},
	}
	if err := optValidator.Validate(nil); err != nil {
		t.Fatalf("expected nil for optional date with nil value, got %v", err)
	}

	if err := optValidator.Validate(12345); err == nil {
		t.Fatal("expected error for non-string date value")
	}
	if err := optValidator.Validate("not-a-date"); err == nil {
		t.Fatal("expected error for invalid date format")
	}

	for _, validDate := range []string{
		"2026-06-15",
		"2026-06-15 10:30:00",
		"2026-06-15T10:30:00Z",
	} {
		if err := optValidator.Validate(validDate); err != nil {
			t.Fatalf("expected valid date %q within range, got %v", validDate, err)
		}
	}

	if err := optValidator.Validate("2025-12-31"); err == nil {
		t.Fatal("expected error for date before min")
	}
	if err := optValidator.Validate("2027-01-01"); err == nil {
		t.Fatal("expected error for date after max")
	}
}
