// upupa_backend/internal/features/realtime/handlers.go
package realtime

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
)

var clientSeq uint64

func RegisterRoutes(r chi.Router) {
	r.Route("/realtime", func(r chi.Router) {
		r.Get("/", handleSSEConnection)
	})
}

func handleSSEConnection(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	flusher, hasFlusher := w.(http.Flusher)
	if !hasFlusher {
		if err := rc.Flush(); err != nil {
			http.Error(w, "Streaming unsupported!", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flush := func() {
		if err := rc.Flush(); err == nil {
			return
		}
		if hasFlusher {
			flusher.Flush()
		}
	}

	seq := atomic.AddUint64(&clientSeq, 1)
	client := &Client{
		ID:     fmt.Sprintf("%d_%d", time.Now().UnixNano(), seq),
		Send:   make(chan []byte, 256),
		Topics: make(map[string]bool),
	}

	topic := r.URL.Query().Get("topic")
	if topic != "" {
		client.Topics[topic] = true
	}

	GlobalHub.register <- client
	defer func() {
		GlobalHub.unregister <- client
	}()

	fmt.Fprintf(w, "event: connected\ndata: {\"clientId\":%q}\n\n", client.ID)
	flush()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return

		case rawMsg, ok := <-client.Send:
			if !ok {
				return
			}
			var msg Message
			if err := json.Unmarshal(rawMsg, &msg); err == nil && msg.Event != "" {
				fmt.Fprintf(w, "event: %s\ndata: %s\n\n", msg.Event, rawMsg)
			} else {
				fmt.Fprintf(w, "data: %s\n\n", rawMsg)
			}
			flush()

		case <-ticker.C:
			fmt.Fprintf(w, ":ping\n\n")
			flush()
		}
	}
}
