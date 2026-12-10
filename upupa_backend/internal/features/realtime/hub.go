// upupa_backend/internal/features/realtime/hub.go
package realtime

import (
	"encoding/json"
	"sync"
)

type Client struct {
	ID     string
	Send   chan []byte
	Topics map[string]bool
	closed bool
}

type SSEHub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
	mutex      sync.RWMutex
}

type Message struct {
	Event   string      `json:"event"`
	Channel string      `json:"channel"`
	Data    interface{} `json:"data"`
}

func NewSSEHub() *SSEHub {
	hub := &SSEHub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan Message, 64),
	}
	go hub.run()
	return hub
}

func (h *SSEHub) removeClientLocked(client *Client) {
	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		if !client.closed {
			client.closed = true
			close(client.Send)
		}
	}
}

func (h *SSEHub) run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client] = true
			h.mutex.Unlock()

		case client := <-h.unregister:
			h.mutex.Lock()
			h.removeClientLocked(client)
			h.mutex.Unlock()

		case message := <-h.broadcast:
			payload, err := json.Marshal(message)
			if err != nil {
				continue
			}

			h.mutex.Lock()
			for client := range h.clients {
				select {
				case client.Send <- payload:
				default:
					h.removeClientLocked(client)
				}
			}
			h.mutex.Unlock()
		}
	}
}

func (h *SSEHub) Broadcast(event string, channel string, data interface{}) {
	if h == nil {
		return
	}
	h.broadcast <- Message{
		Event:   event,
		Channel: channel,
		Data:    data,
	}
}

var GlobalHub = NewSSEHub()
