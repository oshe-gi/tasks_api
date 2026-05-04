package scheduler

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"tasks_api/run"
	"tasks_api/task"
)

// MaxRetries is the number of retries allowed after the initial attempt.
const MaxRetries = 1

// DefaultAttemptTimeout is the per-attempt deadline. It is shorter than the
// maximum simulated duration (10s) so some tasks naturally hit
// context.DeadlineExceeded and exercise the retry path.
const DefaultAttemptTimeout = 8 * time.Second

// Store is the minimal surface the scheduler needs from the persistence layer.
// *store.Store implements this; the scheduler does not import the store package,
// which keeps the dependency arrow pointing one way: server → store, server → scheduler.
type Store interface {
	GetRun(id string) *run.Run
	TasksByRun(runID string) []*task.Task
	UpdateRunStatus(id string, status run.Status)
	UpdateTaskStatus(id string, status task.Status)
	SetTaskResult(id, result string)
	SetTaskFailed(id, errMsg string)
}

type Scheduler struct {
	store          Store
	attemptTimeout time.Duration
}

func New(s Store) *Scheduler {
	return &Scheduler{store: s, attemptTimeout: DefaultAttemptTimeout}
}

// WithAttemptTimeout overrides the per-attempt timeout.
func (s *Scheduler) WithAttemptTimeout(d time.Duration) *Scheduler {
	s.attemptTimeout = d
	return s
}

// Start spawns a background goroutine that executes all tasks of the given run.
// The caller owns ctx cancellation. Today no caller cancels it (HTTP handlers
// pass context.Background), so ctx-driven abort paths are scaffolding for
// future features: graceful shutdown, DELETE /runs/:id, or a run-level deadline.
func (s *Scheduler) Start(ctx context.Context, runID string) {
	go s.execute(ctx, runID)
}

// execute runs all tasks of a run via a fixed-size worker pool.
func (s *Scheduler) execute(ctx context.Context, runID string) {
	r := s.store.GetRun(runID)
	if r == nil {
		return
	}
	tasks := s.store.TasksByRun(runID)
	s.store.UpdateRunStatus(runID, run.StatusRunning)

	workers := r.MaxConcurrency
	if workers < 1 {
		workers = 1
	}

	queue := make(chan *task.Task)
	var wg sync.WaitGroup
	var failures atomic.Int32

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range queue {
				if !s.runTaskWithRetry(ctx, t) {
					failures.Add(1)
				}
			}
		}()
	}

	for _, t := range tasks {
		queue <- t
	}
	close(queue)

	wg.Wait()

	if failures.Load() > 0 {
		s.store.UpdateRunStatus(runID, run.StatusFailed)
	} else {
		s.store.UpdateRunStatus(runID, run.StatusCompleted)
	}
}

// runTaskWithRetry executes one task: an initial attempt plus up to MaxRetries
// retries on failure or per-attempt timeout. Parent ctx cancellation aborts.
// Returns true on success, false if all attempts failed.
//
// The task result on success is persisted via the Store interface and exposed
// through GET /runs/:id/tasks — it is NOT returned from this function.
// The caller (the outer execution loop) only needs pass/fail to aggregate
// the run-level status.
func (s *Scheduler) runTaskWithRetry(ctx context.Context, t *task.Task) bool {
	var lastErr error
	for retry := 0; retry <= MaxRetries; retry++ {
		if retry == 0 {
			s.store.UpdateTaskStatus(t.ID, task.StatusRunning)
		} else {
			s.store.UpdateTaskStatus(t.ID, task.StatusRetrying)
		}

		attemptCtx, cancel := context.WithTimeout(ctx, s.attemptTimeout)
		result, err := t.Perform(attemptCtx)
		cancel()

		if err == nil {
			s.store.SetTaskResult(t.ID, result)
			return true
		}
		lastErr = err

		// Parent cancellation: stop retrying. Today no caller cancels ctx, so
		// this branch is unreachable in practice; it's here for future use
		// (shutdown, DELETE /runs/:id, run-level deadline).
		if ctx.Err() != nil {
			break
		}
	}
	msg := ""
	if lastErr != nil {
		msg = lastErr.Error()
	}
	s.store.SetTaskFailed(t.ID, msg)
	return false
}
