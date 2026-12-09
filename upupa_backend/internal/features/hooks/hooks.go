// upupa_backend/internal/features/hooks/hooks.go
package hooks

import (
	"context"
	"fmt"
	"log"
	"sync"
)

type EventName string

const (
	RecordBeforeCreate EventName = "record.beforeCreate"
	RecordAfterCreate  EventName = "record.afterCreate"
	RecordBeforeUpdate EventName = "record.beforeUpdate"
	RecordAfterUpdate  EventName = "record.afterUpdate"
	RecordAfterDelete  EventName = "record.afterDelete"
)

type Event struct {
	Name       EventName
	Collection string
	RecordID   string
	Data       map[string]interface{}
	Meta       map[string]interface{}
	Ctx        context.Context
}

type HandlerFunc func(event *Event) error

type Bus struct {
	mu       sync.RWMutex
	handlers map[EventName][]HandlerFunc
}

func NewBus() *Bus {
	return &Bus{
		handlers: make(map[EventName][]HandlerFunc),
	}
}

var GlobalBus = NewBus()

func (b *Bus) On(name EventName, fn HandlerFunc) {
	if fn == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[name] = append(b.handlers[name], fn)
}

func (b *Bus) Trigger(event *Event) error {
	if event == nil {
		return nil
	}
	if event.Ctx == nil {
		event.Ctx = context.Background()
	}
	if event.Meta == nil {
		event.Meta = make(map[string]interface{})
	}

	b.mu.RLock()
	list := make([]HandlerFunc, len(b.handlers[event.Name]))
	copy(list, b.handlers[event.Name])
	b.mu.RUnlock()

	for _, fn := range list {
		if err := fn(event); err != nil {
			return fmt.Errorf("hook '%s' failed: %w", event.Name, err)
		}
	}

	return nil
}

func (b *Bus) TriggerAsync(event *Event) {
	if event == nil {
		return
	}
	if event.Ctx == nil {
		event.Ctx = context.Background()
	}
	if event.Meta == nil {
		event.Meta = make(map[string]interface{})
	}

	b.mu.RLock()
	list := make([]HandlerFunc, len(b.handlers[event.Name]))
	copy(list, b.handlers[event.Name])
	b.mu.RUnlock()

	for _, fn := range list {
		go func(h HandlerFunc, ev *Event) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("Recovered panic in async hook '%s': %v", ev.Name, r)
				}
			}()
			if err := h(ev); err != nil {
				log.Printf("Async hook '%s' error: %v", ev.Name, err)
			}
		}(fn, event)
	}
}
