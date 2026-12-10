// upupa_backend/internal/features/cron/scheduler_test.go
package cron

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestScheduler_ValidationRunOnStartAndOverlapGuard(t *testing.T) {
	s := NewScheduler()

	if err := s.AddFunc("", time.Second, func(ctx context.Context) error { return nil }); err == nil {
		t.Fatal("expected error for empty job name")
	}
	if err := s.AddFunc("bad-interval", 0, func(ctx context.Context) error { return nil }); err == nil {
		t.Fatal("expected error for non-positive interval")
	}
	if err := s.AddFunc("nil-fn", time.Second, nil); err == nil {
		t.Fatal("expected error for nil job function")
	}

	var runs atomic.Int32
	started := make(chan struct{}, 1)
	release := make(chan struct{})

	err := s.AddJob("slow-job", 20*time.Millisecond, true, func(ctx context.Context) error {
		n := runs.Add(1)
		if n == 1 {
			select {
			case started <- struct{}{}:
			default:
			}
			<-release
		}
		return nil
	})
	if err != nil {
		t.Fatalf("AddJob failed: %v", err)
	}

	s.Start(context.Background())

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("job did not start on AddJob runOnStart")
	}

	time.Sleep(70 * time.Millisecond)
	if got := runs.Load(); got != 1 {
		t.Fatalf("expected overlap guard to keep runs at 1 while active, got %d", got)
	}

	close(release)
	time.Sleep(40 * time.Millisecond)
	s.Stop()

	if got := runs.Load(); got < 2 {
		t.Fatalf("expected job to run again after release, got %d", got)
	}
}
