// upupa_backend/internal/features/collections/fields/file_test.go
package fields

import "testing"

func TestFileFieldValidator_Validate(t *testing.T) {
	reqValidator := FileFieldValidator{
		Field: SchemaField{Name: "attachment", Type: FieldTypeFile, Required: true},
	}
	if err := reqValidator.Validate(nil); err == nil {
		t.Fatal("expected error for required file field with nil value")
	}
	if err := reqValidator.Validate(""); err == nil {
		t.Fatal("expected error for required file field with empty string")
	}

	validator := FileFieldValidator{
		Field: SchemaField{
			Name:     "docs",
			Type:     FieldTypeFile,
			Required: false,
			Options: map[string]any{
				"maxSelect":         float64(2),
				"allowedExtensions": []string{"pdf", "png"},
				"maxSize":           int64(1024),
			},
		},
	}

	if err := validator.Validate("report.pdf"); err == nil {
		t.Fatal("expected error when single string is passed with maxSelect > 1")
	}

	if err := validator.Validate([]any{"a.pdf", "b.png", "c.pdf"}); err == nil {
		t.Fatal("expected error when file count exceeds maxSelect")
	}

	if err := validator.Validate([]any{"script.exe"}); err == nil {
		t.Fatal("expected error for disallowed file extension")
	}

	oversized := map[string]any{
		"name": "large.png",
		"size": float64(2048),
	}
	if err := validator.Validate([]any{oversized}); err == nil {
		t.Fatal("expected error when file size exceeds maxSize")
	}

	validFile := map[string]any{
		"name": "photo.PNG",
		"size": float64(512),
	}
	if err := validator.Validate([]any{validFile}); err != nil {
		t.Fatalf("expected valid file map to pass, got %v", err)
	}
}
