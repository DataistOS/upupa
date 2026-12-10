// upupa_backend/internal/features/hooks/hooks_test.go
package hooks

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestBus_OnTriggerAndErrorShortCircuit(t *testing.T) {
	bus := NewBus()
	var order []string

	bus.On(RecordBeforeCreate, func(ev *Event) error {
		order = append(order, "first")
		ev.Data["normalized"] = true
		return nil
	})
	bus.On(RecordBeforeCreate, func(ev *Event) error {
		order = append(order, "second-fails")
		return errors.New("validation failed")
	})
	bus.On(RecordBeforeCreate, func(ev *Event) error {
		order = append(order, "third-should-not-run")
		return nil
	})

	ev := &Event{
		Name:       RecordBeforeCreate,
		Collection: "posts",
		RecordID:   "rec_1",
		Data:       map[string]interface{}{},
	}

	err := bus.Trigger(ev)
	if err == nil {
		t.Fatal("expected error when a hook handler fails")
	}
	if len(order) != 2 || order[0] != "first" || order[1] != "second-fails" {
		t.Fatalf("unexpected execution order: %#v", order)
	}
	if ev.Data["normalized"] != true {
		t.Fatal("expected first handler mutation to persist on event")
	}
	if ev.Ctx == nil || ev.Meta == nil {
		t.Fatal("expected Ctx and Meta to be initialized automatically")
	}
}

func TestBus_TriggerAsyncRecoversPanic(t *testing.T) {
	bus := NewBus()
	var wg sync.WaitGroup
	wg.Add(2)

	bus.On(RecordAfterCreate, func(ev *Event) error {
		defer wg.Done()
		panic("async boom")
	})
	bus.On(RecordAfterCreate, func(ev *Event) error {
		defer wg.Done()
		return nil
	})

	bus.TriggerAsync(&Event{
		Name:       RecordAfterCreate,
		Collection: "posts",
		RecordID:   "rec_2",
	})

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for async hooks")
	}
}
