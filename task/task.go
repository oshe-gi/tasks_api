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

// Run executes the simulated workload once. Behavior is fully determined by t.Seed.
// It takes 2-10 seconds, may fail, and respects ctx cancellation/timeout.
func (t *Task) Run(ctx context.Context) (string, error) {
	rng := rand.New(rand.NewSource(t.Seed))

	duration := time.Duration(2+rng.Intn(9)) * time.Second // 2..10s
	shouldFail := rng.Float64() < 0.2

	select {
	case <-time.After(duration):
	case <-ctx.Done():
		return "", ctx.Err()
	}

	if shouldFail {
		return "", fmt.Errorf("task %s failed", t.ID)
	}
	return fmt.Sprintf("ok-%d", rng.Int()), nil
}
