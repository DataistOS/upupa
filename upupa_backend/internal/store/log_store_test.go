// upupa_backend/internal/store/log_store_test.go
package store

import (
	"testing"
	"time"
)

func TestSQLiteStore_RequestLogs(t *testing.T) {
	st := newTestSQLiteStore(t)
	if err := st.InitLogTable(); err != nil {
		t.Fatalf("InitLogTable failed: %v", err)
	}

	base := time.Now().UTC()
	if err := st.SaveLog("GET", "/api/v1/collections", 200, "127.0.0.1", "https://example.com", base); err != nil {
		t.Fatalf("SaveLog #1 failed: %v", err)
	}
	if err := st.SaveLog("POST", "/api/v1/records/posts", 201, "127.0.0.2", "", base.Add(time.Second)); err != nil {
		t.Fatalf("SaveLog #2 failed: %v", err)
	}

	logs, err := st.GetLogs(1)
	if err != nil {
		t.Fatalf("GetLogs failed: %v", err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected 1 log due to limit=1, got %d", len(logs))
	}
	if logs[0].Method != "POST" || logs[0].Status != 201 {
		t.Fatalf("expected latest log POST 201 first, got %+v", logs[0])
	}
}
