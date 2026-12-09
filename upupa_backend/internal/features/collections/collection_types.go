// upupa_backend/internal/features/collections/collection_types.go
package collections

import (
	"fmt"
	"strings"

	"upupa_backend/pkg/models"
)

func NormalizeCollectionType(raw string) string {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" {
		return models.CollectionTypeBase
	}
	return trimmed
}

func ValidateCollectionType(colType string) error {
	switch NormalizeCollectionType(colType) {
	case models.CollectionTypeBase, models.CollectionTypeAuth, models.CollectionTypeView:
		return nil
	default:
		return fmt.Errorf("invalid collection type '%s': allowed types are base, auth, view", colType)
	}
}

// ApplyCollectionTypeDefaults ensures auth collections have required auth fields
// and view collections do not keep mutable indexes.
func ApplyCollectionTypeDefaults(col *models.Collection) error {
	if col == nil {
		return nil
	}

	col.Type = NormalizeCollectionType(col.Type)
	if err := ValidateCollectionType(col.Type); err != nil {
		return err
	}

	if col.Schema == nil {
		col.Schema = []models.Field{}
	}

	if col.Type == models.CollectionTypeAuth {
		hasEmail := false
		hasPasswordHash := false
		for _, f := range col.Schema {
			switch f.Name {
			case "email":
				hasEmail = true
			case "passwordHash":
				hasPasswordHash = true
			}
		}
		if !hasEmail {
			col.Schema = append(col.Schema, models.Field{
				Name:     "email",
				Type:     "string",
				Required: true,
			})
		}
		if !hasPasswordHash {
			col.Schema = append(col.Schema, models.Field{
				Name:     "passwordHash",
				Type:     "string",
				Required: true,
			})
		}
	}

	if col.Type == models.CollectionTypeView {
		col.Indexes = []models.Index{}
	}

	return nil
}

func EnsureWritableCollection(col models.Collection) error {
	if NormalizeCollectionType(col.Type) == models.CollectionTypeView {
		return fmt.Errorf("collection '%s' is of type 'view' and is read-only", col.Name)
	}
	return nil
}
