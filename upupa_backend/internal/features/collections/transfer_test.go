// upupa_backend/internal/features/collections/transfer_test.go
package collections

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"upupa_backend/internal/store"
	"upupa_backend/pkg/models"
)

func newTransferTestHandler(t *testing.T) (*Handler, *store.SQLiteStore) {
	t.Helper()
	st, err := store.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore failed: %v", err)
	}
	t.Cleanup(func() {
		_ = st.DB().Close()
	})
	if err := st.InitSchema(); err != nil {
		t.Fatalf("InitSchema failed: %v", err)
	}
	return NewHandler(st, st, st), st
}

func TestTransfer_ImportExportAndDependencyOrder(t *testing.T) {
	h, st := newTransferTestHandler(t)

	importReq := ImportRequest{
		Collections: []ExportedCollection{
			{
				Name: "comments",
				Type: models.CollectionTypeBase,
				Schema: []models.Field{
					{Name: "post", Type: "relation", CollectionId: "posts", Required: true},
					{Name: "body", Type: "text", Required: true},
				},
			},
			{
				Name: "posts",
				Type: models.CollectionTypeBase,
				Schema: []models.Field{
					{Name: "title", Type: "text", Required: true},
				},
			},
		},
	}

	body, err := json.Marshal(importReq)
	if err != nil {
		t.Fatalf("marshal importReq failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/collections/import", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ImportCollectionsHandler(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created on import, got %d: %s", rec.Code, rec.Body.String())
	}

	var summary ImportSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &summary); err != nil {
		t.Fatalf("unmarshal ImportSummary failed: %v", err)
	}
	if len(summary.Created) != 2 {
		t.Fatalf("expected 2 created collections, got %+v", summary.Created)
	}

	postsCol, err := st.GetByName("posts")
	if err != nil {
		t.Fatalf("GetByName posts failed: %v", err)
	}
	commentsCol, err := st.GetByName("comments")
	if err != nil {
		t.Fatalf("GetByName comments failed: %v", err)
	}
	if commentsCol.Schema[0].CollectionId != postsCol.ID {
		t.Fatalf("expected relation CollectionId %q, got %q", postsCol.ID, commentsCol.Schema[0].CollectionId)
	}

	expReq := httptest.NewRequest(http.MethodPost, "/api/v1/collections/export", bytes.NewBufferString(`{"names":["comments"]}`))
	expRec := httptest.NewRecorder()
	h.ExportCollectionsHandler(expRec, expReq)

	if expRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on export, got %d: %s", expRec.Code, expRec.Body.String())
	}

	var bundle TransferBundle
	if err := json.Unmarshal(expRec.Body.Bytes(), &bundle); err != nil {
		t.Fatalf("unmarshal TransferBundle failed: %v", err)
	}
	if len(bundle.Collections) != 1 || bundle.Collections[0].Name != "comments" {
		t.Fatalf("unexpected exported bundle: %+v", bundle)
	}
	if bundle.Collections[0].Schema[0].CollectionId != "posts" {
		t.Fatalf("expected exported relation CollectionId 'posts', got %q", bundle.Collections[0].Schema[0].CollectionId)
	}
}

func TestTransfer_CircularDependencyAndDryRunDeleteMissing(t *testing.T) {
	h, st := newTransferTestHandler(t)

	_, _, err := h.ApplyImportBundle(ImportRequest{
		Collections: []ExportedCollection{
			{Name: "a", Schema: []models.Field{{Name: "b_ref", Type: "relation", CollectionId: "b"}}},
			{Name: "b", Schema: []models.Field{{Name: "a_ref", Type: "relation", CollectionId: "a"}}},
		},
	})
	if err == nil {
		t.Fatal("expected error for circular relation dependency")
	}

	now := time.Now().UTC()
	if _, err := st.CreateCollection(models.Collection{
		ID:      "col_legacy",
		Name:    "legacy_col",
		Type:    models.CollectionTypeBase,
		Created: now,
		Updated: now,
	}); err != nil {
		t.Fatalf("CreateCollection legacy_col failed: %v", err)
	}

	drySummary, code, err := h.ApplyImportBundle(ImportRequest{
		DryRun:        true,
		DeleteMissing: true,
		Collections: []ExportedCollection{
			{Name: "fresh_col", Type: models.CollectionTypeBase},
		},
	})
	if err != nil {
		t.Fatalf("DryRun ApplyImportBundle failed: %v", err)
	}
	if code != http.StatusOK || len(drySummary.Deleted) != 1 || drySummary.Deleted[0] != "legacy_col" {
		t.Fatalf("unexpected dryRun summary: code=%d summary=%+v", code, drySummary)
	}

	if _, err := st.GetByName("legacy_col"); err != nil {
		t.Fatalf("expected legacy_col to still exist after DryRun, got err=%v", err)
	}
}
