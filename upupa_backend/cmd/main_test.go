// upupa_backend/cmd/main_test.go
package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"upupa_backend/internal/store"
)

func newCmdTestStore(t *testing.T) *store.SQLiteStore {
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
	return st
}

func TestRateLimitMiddleware(t *testing.T) {
	mw := rateLimitMiddleware(2, time.Minute)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		req.Header.Set("X-Forwarded-For", "198.51.100.10")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request #%d expected 200, got %d", i+1, rec.Code)
		}
	}

	req3 := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	req3.Header.Set("X-Forwarded-For", "198.51.100.10")
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3)

	if rec3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding rate limit, got %d", rec3.Code)
	}
	if rec3.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header on 429 response")
	}
}

func TestCorsMiddleware(t *testing.T) {
	t.Setenv("UPUPA_CORS_ORIGINS", "https://app.example.com")

	mw := corsMiddleware()
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))

	optReq := httptest.NewRequest(http.MethodOptions, "/api/v1/collections", nil)
	optReq.Header.Set("Origin", "https://app.example.com")
	optRec := httptest.NewRecorder()
	handler.ServeHTTP(optRec, optReq)

	if optRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for OPTIONS preflight, got %d", optRec.Code)
	}
	if optRec.Header().Get("Access-Control-Allow-Origin") != "https://app.example.com" {
		t.Fatalf("unexpected allow-origin header: %q", optRec.Header().Get("Access-Control-Allow-Origin"))
	}

	disallowedReq := httptest.NewRequest(http.MethodGet, "/api/v1/collections", nil)
	disallowedReq.Header.Set("Origin", "https://evil.example.com")
	disallowedRec := httptest.NewRecorder()
	handler.ServeHTTP(disallowedRec, disallowedReq)

	if disallowedRec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("expected empty allow-origin for disallowed origin, got %q", disallowedRec.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestCreateSystemAndProductCollections(t *testing.T) {
	st := newCmdTestStore(t)

	if err := createSystemCollections(st); err != nil {
		t.Fatalf("createSystemCollections failed: %v", err)
	}
	if err := createSystemCollections(st); err != nil {
		t.Fatalf("second createSystemCollections failed: %v", err)
	}

	usersCol, err := st.GetByName("users")
	if err != nil || !usersCol.System {
		t.Fatalf("expected system collection 'users', got col=%+v err=%v", usersCol, err)
	}

	if err := createProductCollection(st, st); err != nil {
		t.Fatalf("createProductCollection failed: %v", err)
	}
	if err := createProductCollection(st, st); err != nil {
		t.Fatalf("second createProductCollection failed: %v", err)
	}

	prodRec, err := st.GetByID(productCollectionID, productID)
	if err != nil || prodRec.Data["name"] != "Upupa Test Product" {
		t.Fatalf("expected test product record, got rec=%+v err=%v", prodRec, err)
	}
}
