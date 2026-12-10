// upupa_backend/internal/features/realtime/realtime_test.go
package realtime

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandleSSEConnection_StreamsConnectedAndBroadcast(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/realtime?topic=posts", nil)
	rec := httptest.NewRecorder()

	done := make(chan struct{})
	go func() {
		defer close(done)
		handleSSEConnection(rec, req)
	}()

	time.Sleep(30 * time.Millisecond)
	GlobalHub.Broadcast("create", "posts", map[string]string{"id": "1", "title": "Hi"})
	time.Sleep(30 * time.Millisecond)
	cancel()
	<-done

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d; body=%s", rec.Code, rec.Body.String())
	}

	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("expected text/event-stream content type, got %q", ct)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "event: connected") {
		t.Fatalf("expected connected event in stream, got:\n%s", body)
	}
	if !strings.Contains(body, "event: create") {
		t.Fatalf("expected create event in stream, got:\n%s", body)
	}

	scanner := bufio.NewScanner(strings.NewReader(body))
	var foundData bool
	for scanner.Scan() {
		if strings.HasPrefix(scanner.Text(), "data: ") && strings.Contains(scanner.Text(), `"title":"Hi"`) {
			foundData = true
			break
		}
	}
	if !foundData {
		t.Fatalf("expected broadcast data payload in stream, got:\n%s", body)
	}
}
