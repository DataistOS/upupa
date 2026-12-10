// upupa_backend/pkg/models/log_test.go
package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestRequestLog_JSONRoundTrip(t *testing.T) {
	created := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	entry := RequestLog{
		ID:        42,
		Method:    "GET",
		URL:       "/api/v1/collections/posts/records",
		Status:    200,
		IP:        "127.0.0.1",
		Referer:   "https://upupa.local/admin",
		CreatedAt: created,
	}

	raw, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("json.Marshal RequestLog failed: %v", err)
	}

	var decoded RequestLog
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal RequestLog failed: %v", err)
	}

	if decoded.ID != entry.ID ||
		decoded.Method != entry.Method ||
		decoded.URL != entry.URL ||
		decoded.Status != entry.Status ||
		decoded.IP != entry.IP ||
		decoded.Referer != entry.Referer ||
		!decoded.CreatedAt.Equal(entry.CreatedAt) {
		t.Fatalf("decoded RequestLog mismatch: got %+v, want %+v", decoded, entry)
	}
}
