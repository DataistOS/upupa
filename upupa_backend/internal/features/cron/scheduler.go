// upupa_backend/internal/features/cron/scheduler.go
package cron

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"
)

type JobFunc func(ctx context.Context) error

type jobEntry struct {
	name     string
	interval time.Duration
	fn       JobFunc
	runOnAdd bool
}

type Scheduler struct {
	mu      sync.Mutex
	jobs    []jobEntry
	started bool
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func NewScheduler() *Scheduler {
	return &Scheduler{
		jobs: make([]jobEntry, 0),
	}
}

func (s *Scheduler) AddFunc(name string, interval time.Duration, fn JobFunc) error {
	return s.AddJob(name, interval, false, fn)
}

func (s *Scheduler) AddJob(name string, interval time.Duration, runOnStart bool, fn JobFunc) error {
	if name == "" {
		return errors.New("cron: job name is required")
	}
	if interval <= 0 {
		return errors.New("cron: interval must be greater than zero")
	}
	if fn == nil {
		return errors.New("cron: job function cannot be nil")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.jobs = append(s.jobs, jobEntry{
		name:     name,
		interval: interval,
		fn:       fn,
		runOnAdd: runOnStart,
	})
	return nil
}

func (s *Scheduler) Start(parentCtx context.Context) {
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(parentCtx)
	s.cancel = cancel
	s.started = true
	jobsSnapshot := make([]jobEntry, len(s.jobs))
	copy(jobsSnapshot, s.jobs)
	s.mu.Unlock()

	for _, job := range jobsSnapshot {
		s.wg.Add(1)
		go s.runJobLoop(ctx, job)
	}
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	if !s.started {
		s.mu.Unlock()
		return
	}
	cancel := s.cancel
	s.started = false
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	s.wg.Wait()
}

func (s *Scheduler) runJobLoop(ctx context.Context, job jobEntry) {
	defer s.wg.Done()

	var runningMu sync.Mutex
	var isRunning bool

	execute := func() {
		if ctx.Err() != nil {
			return
		}
		runningMu.Lock()
		if isRunning {
			runningMu.Unlock()
			log.Printf("[cron] skipping job '%s': previous run still active", job.name)
			return
		}
		isRunning = true
		runningMu.Unlock()

		defer func() {
			if r := recover(); r != nil {
				log.Printf("[cron] recovered panic in job '%s': %v", job.name, r)
			}
			runningMu.Lock()
			isRunning = false
			runningMu.Unlock()
		}()

		if err := job.fn(ctx); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("[cron] job '%s' error: %s", job.name, fmt.Sprint(err))
		}
	}

	if job.runOnAdd {
		execute()
	}

	ticker := time.NewTicker(job.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			execute()
		}
	}
}
