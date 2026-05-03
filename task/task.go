package task

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusRetrying  Status = "retrying"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

type Task struct {
	ID     string `json:"id"`
	Seed   int64  `json:"seed"`
	Status Status `json:"status"`
	Result string `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}

func New(id string, seed int64) *Task {
	return &Task{ID: id, Seed: seed, Status: StatusPending}
}

// decision captures the fully-deterministic outcome of a task attempt,
// derived purely from the seed. No sleeping, no I/O — easy to unit-test.
type decision struct {
	duration   time.Duration
	shouldFail bool
	result     string
}

// decide draws the task's simulated behavior from a seeded RNG. The draw order
// is part of the contract: callers rely on identical seeds producing identical
// decisions.
func decide(seed int64) decision {
	rng := rand.New(rand.NewSource(seed))
	d := decision{
		duration:   time.Duration(2+rng.Intn(9)) * time.Second, // 2..10s
		shouldFail: rng.Float64() < 0.2,
	}
	d.result = fmt.Sprintf("ok-%d", rng.Int())
	return d
}

// Perform executes the simulated workload once. Behavior is fully determined by t.Seed.
// It takes 2-10 seconds, may fail, and respects ctx cancellation/timeout.
func (t *Task) Perform(ctx context.Context) (string, error) {
	d := decide(t.Seed)

	// ctx is Go's standard cancellation signal. The scheduler wraps each
	// attempt with context.WithTimeout, so ctx.Done() fires either when the
	// timeout elapses or when the caller cancels the run.
	//
	// `select` waits for the first of several channel operations to become
	// ready. Here we race the work (simulated by a timer) against cancellation:
	//   - time.After(duration) — sends on a channel after `duration` elapses;
	//     reaching this case means the task "finished" its simulated work.
	//   - ctx.Done() — closed when the context is cancelled or times out;
	//     reaching this case means we should abort and return ctx.Err()
	//     (context.DeadlineExceeded or context.Canceled).
	// Whichever channel is ready first wins; the other is abandoned.
	select {
	case <-time.After(d.duration):
	case <-ctx.Done():
		return "", ctx.Err()
	}

	if d.shouldFail {
		return "", fmt.Errorf("task %s failed", t.ID)
	}
	return d.result, nil
}
