// upupa_backend/internal/features/collections/fields/file.go
package fields

import (
	"fmt"
	"path/filepath"
	"strings"
)

type FileFieldValidator struct {
	Field SchemaField
}

func (v *FileFieldValidator) Validate(value any) error {
	if value == nil {
		if v.Field.Required {
			return fmt.Errorf("فیلد فایل %s الزامی است", v.Field.Name)
		}
		return nil
	}

	options := v.Field.Options
	if options == nil {
		options = map[string]any{}
	}

	maxSelect, _ := options["maxSelect"].(float64)
	if maxSelect <= 0 {
		maxSelect = 1
	}

	var items []any
	switch val := value.(type) {
	case string:
		if strings.TrimSpace(val) == "" {
			if v.Field.Required {
				return fmt.Errorf("فیلد فایل %s الزامی است", v.Field.Name)
			}
			return nil
		}
		if maxSelect > 1 {
			return fmt.Errorf("فیلد %s باید شامل چند فایل باشد", v.Field.Name)
		}
		items = []any{val}
	case []any:
		if float64(len(val)) > maxSelect {
			return fmt.Errorf("تعداد فایل‌های آپلود شده در فیلد %s بیشتر از حد مجاز است", v.Field.Name)
		}
		items = val
	default:
		return fmt.Errorf("مقدار فیلد فایل %s نامعتبر است", v.Field.Name)
	}

	allowedExts := extractAllowedExtensions(options)
	maxSizeBytes := extractMaxSizeBytes(options)

	for _, item := range items {
		name, size, ok := extractFileMeta(item)
		if !ok {
			return fmt.Errorf("مقدار فایل در فیلد %s نامعتبر است", v.Field.Name)
		}

		if len(allowedExts) > 0 && name != "" {
			ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
			if ext == "" || !allowedExts[ext] {
				return fmt.Errorf("پسوند فایل '%s' در فیلد %s مجاز نیست", name, v.Field.Name)
			}
		}

		if maxSizeBytes > 0 && size > maxSizeBytes {
			return fmt.Errorf("حجم فایل '%s' در فیلد %s از حد مجاز بیشتر است", name, v.Field.Name)
		}
	}

	return nil
}

func extractAllowedExtensions(options map[string]any) map[string]bool {
	result := make(map[string]bool)
	rawList, ok := options["allowedExtensions"]
	if !ok {
		rawList, ok = options["extensions"]
	}
	if !ok || rawList == nil {
		return result
	}

	switch list := rawList.(type) {
	case []string:
		for _, item := range list {
			clean := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(item, ".")))
			if clean != "" {
				result[clean] = true
			}
		}
	case []any:
		for _, item := range list {
			if s, ok := item.(string); ok {
				clean := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(s, ".")))
				if clean != "" {
					result[clean] = true
				}
			}
		}
	case string:
		for _, part := range strings.Split(list, ",") {
			clean := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(part, ".")))
			if clean != "" {
				result[clean] = true
			}
		}
	}
	return result
}

func extractMaxSizeBytes(options map[string]any) int64 {
	raw, ok := options["maxSize"]
	if !ok || raw == nil {
		return 0
	}
	switch v := raw.(type) {
	case float64:
		if v > 0 {
			return int64(v)
		}
	case int:
		if v > 0 {
			return int64(v)
		}
	case int64:
		if v > 0 {
			return v
		}
	}
	return 0
}

func extractFileMeta(item any) (name string, size int64, ok bool) {
	switch v := item.(type) {
	case string:
		return strings.TrimSpace(v), 0, true
	case map[string]any:
		if n, exists := v["name"].(string); exists {
			name = strings.TrimSpace(n)
		} else if fn, exists := v["filename"].(string); exists {
			name = strings.TrimSpace(fn)
		}
		if s, exists := v["size"].(float64); exists && s >= 0 {
			size = int64(s)
		} else if sInt, exists := v["size"].(int); exists && sInt >= 0 {
			size = int64(sInt)
		}
		return name, size, true
	default:
		return "", 0, false
	}
}
