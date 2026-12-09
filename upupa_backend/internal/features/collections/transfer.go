// upupa_backend/internal/features/collections/transfer.go
package collections

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"upupa_backend/internal/store"
	"upupa_backend/pkg/models"
)

const transferSchemaVersion = "1.0"

// ExportedCollection represents a portable collection schema definition.
type ExportedCollection struct {
	Name   string         `json:"name"`
	Type   string         `json:"type,omitempty"`
	Schema []models.Field `json:"schema"`
	Rules  []models.Rule  `json:"rules"`
}

// TransferBundle is the standard JSON payload for exporting and importing collections.
type TransferBundle struct {
	Version     string               `json:"version"`
	ExportedAt  time.Time            `json:"exportedAt"`
	Collections []ExportedCollection `json:"collections"`
}

// ExportRequest allows exporting all non-system collections or a specific subset by name.
type ExportRequest struct {
	Names []string `json:"names,omitempty"`
}

// ImportRequest defines payload options for importing collection schemas.
type ImportRequest struct {
	Collections   []ExportedCollection `json:"collections"`
	DryRun        bool                 `json:"dryRun,omitempty"`
	DeleteMissing bool                 `json:"deleteMissing,omitempty"`
}

// ImportSummary reports what was created, updated, deleted, or skipped during import.
type ImportSummary struct {
	DryRun  bool     `json:"dryRun"`
	Created []string `json:"created"`
	Updated []string `json:"updated"`
	Deleted []string `json:"deleted"`
	Skipped []string `json:"skipped"`
}

// ExportCollectionsHandler exports non-system collections as a JSON bundle.
func (h *Handler) ExportCollectionsHandler(w http.ResponseWriter, r *http.Request) {
	var req ExportRequest
	if r.Body != nil && r.Body != http.NoBody {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
			h.respondWithError(w, http.StatusBadRequest, "Invalid export request payload")
			return
		}
	}

	allCols, err := h.Collections.GetAll()
	if err != nil {
		log.Printf("Error fetching collections for export: %v", err)
		h.respondWithError(w, http.StatusInternalServerError, "Failed to retrieve collections")
		return
	}

	idToName := make(map[string]string, len(allCols))
	for _, c := range allCols {
		idToName[c.ID] = c.Name
	}

	selectedSet := make(map[string]bool)
	for _, n := range req.Names {
		slug := models.Slugify(strings.TrimSpace(n))
		if slug != "" {
			selectedSet[slug] = true
		}
	}
	filterByName := len(selectedSet) > 0

	exported := make([]ExportedCollection, 0)
	for _, col := range allCols {
		if col.System {
			continue
		}
		if filterByName && !selectedSet[col.Name] {
			continue
		}

		schema := make([]models.Field, 0, len(col.Schema))
		for _, f := range col.Schema {
			fieldCopy := f
			if fieldCopy.Type == "relation" && fieldCopy.CollectionId != "" {
				if targetName, ok := idToName[fieldCopy.CollectionId]; ok {
					fieldCopy.CollectionId = targetName
				}
			}
			schema = append(schema, fieldCopy)
		}

		rules := make([]models.Rule, 0, len(col.Rules))
		rules = append(rules, col.Rules...)

		exported = append(exported, ExportedCollection{
			Name:   col.Name,
			Type:   NormalizeCollectionType(col.Type),
			Schema: schema,
			Rules:  rules,
		})
	}

	bundle := TransferBundle{
		Version:     transferSchemaVersion,
		ExportedAt:  time.Now().UTC(),
		Collections: exported,
	}

	h.respondWithJSON(w, http.StatusOK, bundle)
}

// ApplyImportBundle validates, sorts by dependency, and applies a collection transfer request.
func (h *Handler) ApplyImportBundle(req ImportRequest) (*ImportSummary, int, error) {
	if len(req.Collections) == 0 && !req.DeleteMissing {
		return nil, http.StatusBadRequest, fmt.Errorf("collections list cannot be empty")
	}

	normalized, err := normalizeImportCollections(req.Collections)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}

	ordered, err := sortCollectionsByDependency(normalized)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}

	existingCols, err := h.Collections.GetAll()
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("failed to retrieve existing collections: %w", err)
	}

	nameToID := make(map[string]string, len(existingCols)+len(ordered))
	existingByName := make(map[string]models.Collection, len(existingCols))
	for _, c := range existingCols {
		existingByName[c.Name] = c
		nameToID[c.Name] = c.ID
	}

	summary := &ImportSummary{
		DryRun:  req.DryRun,
		Created: []string{},
		Updated: []string{},
		Deleted: []string{},
		Skipped: []string{},
	}

	importedNames := make(map[string]bool, len(ordered))

	for _, item := range ordered {
		importedNames[item.Name] = true
		resolvedSchema := resolveRelationIDs(item.Schema, nameToID)
		colType := NormalizeCollectionType(item.Type)
		if err := ValidateCollectionType(colType); err != nil {
			return nil, http.StatusBadRequest, err
		}

		if existing, exists := existingByName[item.Name]; exists {
			if existing.System {
				summary.Skipped = append(summary.Skipped, item.Name)
				continue
			}

			if !req.DryRun {
				existing.Type = colType
				existing.Schema = resolvedSchema
				existing.Rules = item.Rules
				existing.Updated = time.Now()
				if err := ApplyCollectionTypeDefaults(&existing); err != nil {
					return nil, http.StatusBadRequest, err
				}
				updatedCol, err := h.Collections.UpdateCollection(existing)
				if err != nil {
					return nil, http.StatusInternalServerError, fmt.Errorf("failed to update collection '%s': %w", item.Name, err)
				}
				if sqliteStore, ok := h.Collections.(*store.SQLiteStore); ok {
					if err := SyncCollectionIndexes(sqliteStore.DB(), *updatedCol); err != nil {
						return nil, http.StatusInternalServerError, fmt.Errorf("failed to sync indexes for '%s': %w", item.Name, err)
					}
				}
				nameToID[item.Name] = updatedCol.ID
			}
			summary.Updated = append(summary.Updated, item.Name)
		} else {
			now := time.Now()
			newID := models.NewID()
			if !req.DryRun {
				newCol := models.Collection{
					ID:      newID,
					Name:    item.Name,
					Type:    colType,
					System:  false,
					Created: now,
					Updated: now,
					Schema:  resolvedSchema,
					Rules:   item.Rules,
				}
				if err := ApplyCollectionTypeDefaults(&newCol); err != nil {
					return nil, http.StatusBadRequest, err
				}
				createdCol, err := h.Collections.CreateCollection(newCol)
				if err != nil {
					if strings.Contains(err.Error(), "UNIQUE constraint failed") {
						return nil, http.StatusConflict, fmt.Errorf("collection '%s' conflicts with an existing collection", item.Name)
					}
					return nil, http.StatusInternalServerError, fmt.Errorf("failed to create collection '%s': %w", item.Name, err)
				}
				if sqliteStore, ok := h.Collections.(*store.SQLiteStore); ok {
					if err := SyncCollectionIndexes(sqliteStore.DB(), *createdCol); err != nil {
						return nil, http.StatusInternalServerError, fmt.Errorf("failed to sync indexes for '%s': %w", item.Name, err)
					}
				}
				nameToID[item.Name] = createdCol.ID
			} else {
				nameToID[item.Name] = newID
			}
			summary.Created = append(summary.Created, item.Name)
		}
	}

	if req.DeleteMissing {
		for _, c := range existingCols {
			if c.System || importedNames[c.Name] {
				continue
			}
			if !req.DryRun {
				if err := h.Collections.DeleteCollection(c.Name); err != nil && err != sql.ErrNoRows {
					return nil, http.StatusInternalServerError, fmt.Errorf("failed to delete collection '%s': %w", c.Name, err)
				}
			}
			summary.Deleted = append(summary.Deleted, c.Name)
		}
	}

	statusCode := http.StatusOK
	if !req.DryRun && len(summary.Created) > 0 && len(summary.Updated) == 0 && len(summary.Deleted) == 0 {
		statusCode = http.StatusCreated
	}

	return summary, statusCode, nil
}

// ImportCollectionsHandler validates, orders, and applies imported collection schemas.
func (h *Handler) ImportCollectionsHandler(w http.ResponseWriter, r *http.Request) {
	var req ImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid import request payload")
		return
	}

	summary, statusCode, err := h.ApplyImportBundle(req)
	if err != nil {
		h.respondWithError(w, statusCode, err.Error())
		return
	}

	h.respondWithJSON(w, statusCode, summary)
}

func resolveRelationIDs(schema []models.Field, nameToID map[string]string) []models.Field {
	resolved := make([]models.Field, 0, len(schema))
	for _, f := range schema {
		fieldCopy := f
		if fieldCopy.Type == "relation" && fieldCopy.CollectionId != "" {
			slug := models.Slugify(strings.TrimSpace(fieldCopy.CollectionId))
			if targetID, ok := nameToID[slug]; ok {
				fieldCopy.CollectionId = targetID
			}
		}
		resolved = append(resolved, fieldCopy)
	}
	return resolved
}

func normalizeImportCollections(items []ExportedCollection) ([]ExportedCollection, error) {
	seen := make(map[string]bool, len(items))
	result := make([]ExportedCollection, 0, len(items))

	for _, item := range items {
		slug := models.Slugify(strings.TrimSpace(item.Name))
		if slug == "" {
			return nil, fmt.Errorf("collection name cannot be empty")
		}
		if seen[slug] {
			return nil, fmt.Errorf("duplicate collection name '%s' in import payload", slug)
		}
		seen[slug] = true

		colType := NormalizeCollectionType(item.Type)
		if err := ValidateCollectionType(colType); err != nil {
			return nil, err
		}

		schema := item.Schema
		if schema == nil {
			schema = []models.Field{}
		}
		rules := item.Rules
		if rules == nil {
			rules = []models.Rule{}
		}

		for i := range schema {
			if schema[i].Type == "relation" && schema[i].CollectionId != "" {
				schema[i].CollectionId = strings.TrimSpace(schema[i].CollectionId)
			}
		}

		result = append(result, ExportedCollection{
			Name:   slug,
			Type:   colType,
			Schema: schema,
			Rules:  rules,
		})
	}

	return result, nil
}

// sortCollectionsByDependency orders collections so relation targets come before dependents.
func sortCollectionsByDependency(items []ExportedCollection) ([]ExportedCollection, error) {
	byName := make(map[string]ExportedCollection, len(items))
	for _, item := range items {
		byName[item.Name] = item
	}

	// state: 0 = unvisited, 1 = visiting (cycle check), 2 = visited
	state := make(map[string]int, len(items))
	ordered := make([]ExportedCollection, 0, len(items))

	var visit func(name string) error
	visit = func(name string) error {
		switch state[name] {
		case 1:
			return fmt.Errorf("circular relation dependency detected involving collection '%s'", name)
		case 2:
			return nil
		}

		col, exists := byName[name]
		if !exists {
			return nil
		}

		state[name] = 1
		for _, field := range col.Schema {
			if field.Type == "relation" && field.CollectionId != "" {
				targetSlug := models.Slugify(field.CollectionId)
				if _, inBundle := byName[targetSlug]; inBundle && targetSlug != name {
					if err := visit(targetSlug); err != nil {
						return err
					}
				}
			}
		}
		state[name] = 2
		ordered = append(ordered, col)
		return nil
	}

	for _, item := range items {
		if err := visit(item.Name); err != nil {
			return nil, err
		}
	}

	return ordered, nil
}
