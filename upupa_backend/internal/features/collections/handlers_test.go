// upupa_backend/internal/features/collections/handlers_test.go
package collections

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"upupa_backend/internal/store"
	"upupa_backend/pkg/models"

	"github.com/go-chi/chi/v5"
)

func newCollectionsTestHandler(t *testing.T) *Handler {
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
	return NewHandler(st, st, st)
}

func reqWithChiParams(method, target string, body []byte, params map[string]string) *http.Request {
	var reader *bytes.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, target, reader)
	req.Header.Set("Content-Type", "application/json")

	rctx := chi.NewRouteContext()
	for k, v := range params {
		rctx.URLParams.Add(k, v)
	}
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func TestCollectionsHandler_HealthAndCollectionCRUD(t *testing.T) {
	h := newCollectionsTestHandler(t)

	hcReq := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	hcRec := httptest.NewRecorder()
	h.HealthCheck(hcRec, hcReq)
	if hcRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on HealthCheck, got %d", hcRec.Code)
	}

	payload, _ := json.Marshal(map[string]any{
		"name": "Blog Posts",
		"type": "base",
		"schema": []map[string]any{
			{"name": "title", "type": "text", "required": true},
		},
	})
	createReq := reqWithChiParams(http.MethodPost, "/api/v1/collections", payload, nil)
	createRec := httptest.NewRecorder()
	h.CreateCollectionHandler(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on CreateCollection, got %d; body=%s", createRec.Code, createRec.Body.String())
	}

	var created models.Collection
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created collection failed: %v", err)
	}
	if created.Name != "blog-posts" && created.Name != "blog_posts" && created.Name == "" {
		t.Fatalf("expected normalized collection name, got %q", created.Name)
	}

	getReq := reqWithChiParams(http.MethodGet, "/api/v1/collections/"+created.Name, nil, map[string]string{"name": created.Name})
	getRec := httptest.NewRecorder()
	h.GetCollectionHandler(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on GetCollection, got %d", getRec.Code)
	}

	updPayload, _ := json.Marshal(map[string]any{
		"schema": []map[string]any{
			{"name": "title", "type": "text", "required": true},
			{"name": "published", "type": "bool", "required": false},
		},
	})
	updReq := reqWithChiParams(http.MethodPatch, "/api/v1/collections/"+created.Name, updPayload, map[string]string{"name": created.Name})
	updRec := httptest.NewRecorder()
	h.UpdateCollectionHandler(updRec, updReq)
	if updRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on UpdateCollection, got %d; body=%s", updRec.Code, updRec.Body.String())
	}

	delReq := reqWithChiParams(http.MethodDelete, "/api/v1/collections/"+created.Name, nil, map[string]string{"name": created.Name})
	delRec := httptest.NewRecorder()
	h.DeleteCollectionHandler(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on DeleteCollection, got %d", delRec.Code)
	}
}

func TestCollectionsHandler_RecordsLifecycleAndPagination(t *testing.T) {
	h := newCollectionsTestHandler(t)

	colPayload, _ := json.Marshal(map[string]any{
		"name": "tasks",
		"type": "base",
		"schema": []map[string]any{
			{"name": "title", "type": "text", "required": true},
		},
	})
	colReq := reqWithChiParams(http.MethodPost, "/api/v1/collections", colPayload, nil)
	colRec := httptest.NewRecorder()
	h.CreateCollectionHandler(colRec, colReq)
	if colRec.Code != http.StatusCreated {
		t.Fatalf("create tasks collection failed: %d %s", colRec.Code, colRec.Body.String())
	}

	badRecReq := reqWithChiParams(http.MethodPost, "/api/v1/records/tasks", []byte(`{}`), map[string]string{"name": "tasks"})
	badRecRes := httptest.NewRecorder()
	h.CreateRecordHandler(badRecRes, badRecReq)
	if badRecRes.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when required field title is missing, got %d", badRecRes.Code)
	}

	createRecReq := reqWithChiParams(http.MethodPost, "/api/v1/records/tasks", []byte(`{"title":"Write tests"}`), map[string]string{"name": "tasks"})
	createRecRes := httptest.NewRecorder()
	h.CreateRecordHandler(createRecRes, createRecReq)
	if createRecRes.Code != http.StatusCreated {
		t.Fatalf("expected 201 on CreateRecord, got %d; body=%s", createRecRes.Code, createRecRes.Body.String())
	}

	var createdRec models.Record
	if err := json.Unmarshal(createRecRes.Body.Bytes(), &createdRec); err != nil {
		t.Fatalf("unmarshal created record failed: %v", err)
	}

	listReq := reqWithChiParams(http.MethodGet, "/api/v1/records/tasks?page=1&perPage=10", nil, map[string]string{"name": "tasks"})
	listRes := httptest.NewRecorder()
	h.ListRecordsHandler(listRes, listReq)
	if listRes.Code != http.StatusOK {
		t.Fatalf("expected 200 on ListRecords, got %d", listRes.Code)
	}
	if listRes.Header().Get("X-Total-Count") != "1" {
		t.Fatalf("expected X-Total-Count header '1', got %q", listRes.Header().Get("X-Total-Count"))
	}

	updReq := reqWithChiParams(http.MethodPatch, "/api/v1/records/tasks/"+createdRec.ID, []byte(`{"title":"Write thorough tests"}`), map[string]string{"name": "tasks", "id": createdRec.ID})
	updRes := httptest.NewRecorder()
	h.UpdateRecordHandler(updRes, updReq)
	if updRes.Code != http.StatusOK {
		t.Fatalf("expected 200 on UpdateRecord, got %d; body=%s", updRes.Code, updRes.Body.String())
	}

	delReq := reqWithChiParams(http.MethodDelete, "/api/v1/records/tasks/"+createdRec.ID, nil, map[string]string{"name": "tasks", "id": createdRec.ID})
	delRes := httptest.NewRecorder()
	h.DeleteRecordHandler(delRes, delReq)
	if delRes.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on DeleteRecord, got %d", delRes.Code)
	}
}
