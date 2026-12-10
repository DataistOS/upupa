// upupa_backend/internal/features/collections/batch_test.go
package collections

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"upupa_backend/internal/store"
	"upupa_backend/pkg/models"
)

func setupBatchTestCollection(t *testing.T, h *Handler, name string) models.Collection {
	t.Helper()
	payload, _ := json.Marshal(map[string]any{
		"name": name,
		"type": "base",
		"schema": []map[string]any{
			{"name": "title", "type": "text", "required": true},
		},
	})
	req := reqWithChiParams(http.MethodPost, "/api/v1/collections", payload, nil)
	rec := httptest.NewRecorder()
	h.CreateCollectionHandler(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("setup collection failed: %d %s", rec.Code, rec.Body.String())
	}
	var col models.Collection
	if err := json.Unmarshal(rec.Body.Bytes(), &col); err != nil {
		t.Fatalf("unmarshal collection failed: %v", err)
	}
	return col
}

func TestBatchRecordsHandler_CreateUpdateDeleteAndMixedResult(t *testing.T) {
	h := newCollectionsTestHandler(t)
	col := setupBatchTestCollection(t, h, "notes")

	createBatchBody, _ := json.Marshal(BatchRequest{
		Operations: []BatchOperation{
			{Action: BatchActionCreate, Data: map[string]interface{}{"title": "Note 1"}},
			{Action: BatchActionCreate, Data: map[string]interface{}{"title": "Note 2"}},
		},
	})
	req1 := reqWithChiParams(http.MethodPost, "/api/v1/records/"+col.Name+"/batch", createBatchBody, map[string]string{"name": col.Name})
	rec1 := httptest.NewRecorder()
	h.BatchRecordsHandler(rec1, req1)

	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200 on create batch, got %d; body=%s", rec1.Code, rec1.Body.String())
	}

	var resp1 BatchResponse
	if err := json.Unmarshal(rec1.Body.Bytes(), &resp1); err != nil {
		t.Fatalf("unmarshal batch response failed: %v", err)
	}
	if resp1.Total != 2 || resp1.Succeeded != 2 || resp1.Failed != 0 {
		t.Fatalf("unexpected batch counts: %+v", resp1)
	}

	firstID := resp1.Results[0].ID
	secondID := resp1.Results[1].ID

	mixedBody, _ := json.Marshal(BatchRequest{
		Operations: []BatchOperation{
			{Action: BatchActionUpdate, ID: firstID, Data: map[string]interface{}{"title": "Note 1 Updated"}},
			{Action: BatchActionUpdate, ID: "nonexistent_id", Data: map[string]interface{}{"title": "Ghost"}},
		},
	})
	req2 := reqWithChiParams(http.MethodPost, "/api/v1/records/"+col.Name+"/batch", mixedBody, map[string]string{"name": col.Name})
	rec2 := httptest.NewRecorder()
	h.BatchRecordsHandler(rec2, req2)

	if rec2.Code != http.StatusMultiStatus {
		t.Fatalf("expected 207 Multi-Status on mixed batch, got %d; body=%s", rec2.Code, rec2.Body.String())
	}

	delBody, _ := json.Marshal(BatchRequest{
		Operations: []BatchOperation{
			{Action: BatchActionDelete, ID: secondID},
		},
	})
	req3 := reqWithChiParams(http.MethodPost, "/api/v1/records/"+col.Name+"/batch", delBody, map[string]string{"name": col.Name})
	rec3 := httptest.NewRecorder()
	h.BatchRecordsHandler(rec3, req3)

	if rec3.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete batch, got %d; body=%s", rec3.Code, rec3.Body.String())
	}
}

func TestBatchRecordsHandler_AtomicValidationRejectsBeforeExecution(t *testing.T) {
	h := newCollectionsTestHandler(t)
	col := setupBatchTestCollection(t, h, "atomic_items")

	atomicBadBody, _ := json.Marshal(BatchRequest{
		Atomic: true,
		Operations: []BatchOperation{
			{Action: BatchActionCreate, Data: map[string]interface{}{"title": "Valid First"}},
			{Action: BatchActionCreate, Data: map[string]interface{}{}},
		},
	})
	req := reqWithChiParams(http.MethodPost, "/api/v1/records/"+col.Name+"/batch", atomicBadBody, map[string]string{"name": col.Name})
	rec := httptest.NewRecorder()
	h.BatchRecordsHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when atomic batch has invalid op, got %d; body=%s", rec.Code, rec.Body.String())
	}

	records, err := h.Records.ListRecords(col.ID, store.ListOptions{})
	if err == nil && len(records) != 0 {
		t.Fatalf("expected 0 records created when atomic validation failed, got %d", len(records))
	}
}
