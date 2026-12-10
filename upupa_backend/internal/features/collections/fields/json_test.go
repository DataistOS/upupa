// upupa_backend/internal/features/collections/fields/json_test.go
package fields

import "testing"

func TestJsonFieldValidator_Validate(t *testing.T) {
	reqValidator := JsonFieldValidator{
		Field: SchemaField{Name: "metadata", Type: FieldTypeJson, Required: true},
	}
	if err := reqValidator.Validate(nil); err == nil {
		t.Fatal("expected error for required json field with nil value")
	}

	optValidator := JsonFieldValidator{
		Field: SchemaField{Name: "metadata", Type: FieldTypeJson, Required: false},
	}
	if err := optValidator.Validate(nil); err != nil {
		t.Fatalf("expected nil for optional json field with nil value, got %v", err)
	}

	validPayloads := []any{
		map[string]any{"theme": "dark", "retries": 3},
		[]any{"a", "b", "c"},
		"plain-string",
		42,
	}
	for _, p := range validPayloads {
		if err := optValidator.Validate(p); err != nil {
			t.Fatalf("expected valid json value %#v to pass, got %v", p, err)
		}
	}

	if err := optValidator.Validate(make(chan int)); err == nil {
		t.Fatal("expected error for unmarshalable Go channel in JsonFieldValidator")
	}
}
