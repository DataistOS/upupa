// upupa_backend/internal/features/profile/handlers_test.go
package profile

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

func newProfileTestHandler(t *testing.T) (*Handler, *store.SQLiteStore) {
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
	return NewHandler(st, st), st
}

func TestGetProfileHandler_UnauthorizedAndStats(t *testing.T) {
	h, st := newProfileTestHandler(t)

	unauthReq := httptest.NewRequest(http.MethodGet, "/api/v1/profile", nil)
	unauthRec := httptest.NewRecorder()
	h.GetProfileHandler(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without Bearer token, got %d", unauthRec.Code)
	}

	now := time.Now().UTC()
	_, err := st.CreateCollection(models.Collection{
		ID:      "col_articles",
		Name:    "articles",
		Type:    models.CollectionTypeBase,
		Created: now,
		Updated: now,
	})
	if err != nil {
		t.Fatalf("CreateCollection failed: %v", err)
	}

	_, err = st.CreateRecord(models.Record{
		ID:           "rec_1",
		CollectionID: "col_articles",
		Data:         map[string]interface{}{"title": "Hello"},
		Created:      now,
		Updated:      now,
	})
	if err != nil {
		t.Fatalf("CreateRecord failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/profile", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	rec := httptest.NewRecorder()
	h.GetProfileHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on GetProfileHandler, got %d; body=%s", rec.Code, rec.Body.String())
	}

	var body struct {
		Email            string `json:"email"`
		Role             string `json:"role"`
		TotalCollections int    `json:"total_collections"`
		TotalRecords     int64  `json:"total_records"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal profile response failed: %v", err)
	}
	if body.TotalCollections != 1 || body.TotalRecords != 1 {
		t.Fatalf("expected 1 collection and 1 record, got %+v", body)
	}
}

func TestUpdateProfileHandler_ValidationAndSuccess(t *testing.T) {
	h, _ := newProfileTestHandler(t)

	noAuthReq := httptest.NewRequest(http.MethodPatch, "/api/v1/profile", bytes.NewBufferString(`{"email":"a@b.com"}`))
	noAuthRec := httptest.NewRecorder()
	h.UpdateProfileHandler(noAuthRec, noAuthReq)
	if noAuthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without auth, got %d", noAuthRec.Code)
	}

	badJSONReq := httptest.NewRequest(http.MethodPatch, "/api/v1/profile", bytes.NewBufferString(`{invalid`))
	badJSONReq.Header.Set("Authorization", "Bearer test-token")
	badJSONRec := httptest.NewRecorder()
	h.UpdateProfileHandler(badJSONRec, badJSONReq)
	if badJSONRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid JSON, got %d", badJSONRec.Code)
	}

	okReq := httptest.NewRequest(http.MethodPatch, "/api/v1/profile", bytes.NewBufferString(`{"email":"admin@upupa.local"}`))
	okReq.Header.Set("Authorization", "Bearer test-token")
	okRec := httptest.NewRecorder()
	h.UpdateProfileHandler(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid request, got %d; body=%s", okRec.Code, okRec.Body.String())
	}
}
