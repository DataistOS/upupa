// upupa_backend/internal/features/collections/indexes.go
package collections

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"upupa_backend/pkg/models"
)

var safeIdentifierRegex = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func isValidFieldName(name string) bool {
	return safeIdentifierRegex.MatchString(name)
}

func BuildIndexName(colID string, idx models.Index) string {
	cleanID := regexp.MustCompile(`[^a-zA-Z0-9_]`).ReplaceAllString(colID, "_")
	if idx.Name != "" {
		cleanName := regexp.MustCompile(`[^a-zA-Z0-9_]`).ReplaceAllString(idx.Name, "_")
		return fmt.Sprintf("idx_upupa_%s_%s", cleanID, cleanName)
	}
	return fmt.Sprintf("idx_upupa_%s_%s", cleanID, strings.Join(idx.Fields, "_"))
}

func ValidateCollectionIndexes(col models.Collection) error {
	schemaFieldSet := make(map[string]struct{}, len(col.Schema))
	for _, f := range col.Schema {
		if f.Name != "" {
			schemaFieldSet[f.Name] = struct{}{}
		}
	}

	seenNames := make(map[string]struct{}, len(col.Indexes))
	for i, idx := range col.Indexes {
		if len(idx.Fields) == 0 {
			return fmt.Errorf("index #%d must specify at least one field", i+1)
		}

		seenFieldInIdx := make(map[string]struct{}, len(idx.Fields))
		for _, fieldName := range idx.Fields {
			if fieldName == "" || !isValidFieldName(fieldName) {
				return fmt.Errorf("invalid field name '%s' in index", fieldName)
			}
			if _, exists := schemaFieldSet[fieldName]; !exists {
				return fmt.Errorf("field '%s' in index does not exist in collection schema", fieldName)
			}
			if _, dup := seenFieldInIdx[fieldName]; dup {
				return fmt.Errorf("duplicate field '%s' within the same index", fieldName)
			}
			seenFieldInIdx[fieldName] = struct{}{}
		}

		canonicalName := BuildIndexName(col.ID, idx)
		if _, exists := seenNames[canonicalName]; exists {
			return fmt.Errorf("duplicate index definition for '%s'", canonicalName)
		}
		seenNames[canonicalName] = struct{}{}
	}

	return nil
}

func SyncCollectionIndexes(db *sql.DB, col models.Collection) error {
	if err := ValidateCollectionIndexes(col); err != nil {
		return err
	}

	cleanID := regexp.MustCompile(`[^a-zA-Z0-9_]`).ReplaceAllString(col.ID, "_")
	prefix := fmt.Sprintf("idx_upupa_%s_", cleanID)

	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'index' AND tbl_name = 'records' AND name LIKE ?`, prefix+"%")
	if err != nil {
		return fmt.Errorf("failed to query existing sqlite indexes: %w", err)
	}

	var existingNames []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return err
		}
		existingNames = append(existingNames, name)
	}
	rows.Close()

	desiredNames := make(map[string]struct{}, len(col.Indexes))
	for _, idx := range col.Indexes {
		idxName := BuildIndexName(col.ID, idx)
		desiredNames[idxName] = struct{}{}

		exprs := make([]string, len(idx.Fields))
		for i, fieldName := range idx.Fields {
			exprs[i] = fmt.Sprintf("json_extract(data, '$.%s')", fieldName)
		}

		uniqueKeyword := ""
		if idx.Unique {
			uniqueKeyword = "UNIQUE "
		}

		createSQL := fmt.Sprintf(
			"CREATE %sINDEX IF NOT EXISTS %s ON records (%s) WHERE collection_id = '%s'",
			uniqueKeyword,
			idxName,
			strings.Join(exprs, ", "),
			strings.ReplaceAll(col.ID, "'", "''"),
		)

		if _, err := db.Exec(createSQL); err != nil {
			return fmt.Errorf("failed to create index '%s': %w", idxName, err)
		}
	}

	for _, existing := range existingNames {
		if _, keep := desiredNames[existing]; !keep {
			if _, err := db.Exec(fmt.Sprintf("DROP INDEX IF EXISTS %s", existing)); err != nil {
				return fmt.Errorf("failed to drop index '%s': %w", existing, err)
			}
		}
	}

	return nil
}

func DropCollectionIndexes(db *sql.DB, colID string) error {
	cleanID := regexp.MustCompile(`[^a-zA-Z0-9_]`).ReplaceAllString(colID, "_")
	prefix := fmt.Sprintf("idx_upupa_%s_", cleanID)

	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'index' AND tbl_name = 'records' AND name LIKE ?`, prefix+"%")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		if _, err := db.Exec(fmt.Sprintf("DROP INDEX IF EXISTS %s", name)); err != nil {
			return err
		}
	}
	return rows.Err()
}

func CheckUniqueIndexes(db *sql.DB, col models.Collection, data map[string]interface{}, excludeRecordID string) error {
	for _, idx := range col.Indexes {
		if !idx.Unique || len(idx.Fields) == 0 {
			continue
		}

		var conditions []string
		var args []interface{}
		hasAllValues := true

		for _, fieldName := range idx.Fields {
			val, exists := data[fieldName]
			if !exists || val == nil {
				hasAllValues = false
				break
			}
			if strVal, ok := val.(string); ok && strVal == "" {
				hasAllValues = false
				break
			}

			conditions = append(conditions, fmt.Sprintf("json_extract(data, '$.%s') = ?", fieldName))
			args = append(args, val)
		}

		if !hasAllValues {
			continue
		}

		query := fmt.Sprintf(
			"SELECT id FROM records WHERE collection_id = ? AND %s",
			strings.Join(conditions, " AND "),
		)
		queryArgs := append([]interface{}{col.ID}, args...)

		if excludeRecordID != "" {
			query += " AND id != ?"
			queryArgs = append(queryArgs, excludeRecordID)
		}
		query += " LIMIT 1"

		var conflictID string
		err := db.QueryRow(query, queryArgs...).Scan(&conflictID)
		if err == nil {
			return fmt.Errorf("unique index violation on fields (%s)", strings.Join(idx.Fields, ", "))
		}
		if err != sql.ErrNoRows {
			return fmt.Errorf("failed checking unique index: %w", err)
		}
	}

	var _ = json.Marshal
	return nil
}
