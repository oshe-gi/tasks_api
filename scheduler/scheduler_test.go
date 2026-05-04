package scheduler

import (
	"context"
	"testing"
	"time"

	"tasks_api/run"
	"tasks_api/store"
	"tasks_api/task"
)

// seedThatFails returns a seed whose Decide(seed).ShouldFail is true.
func seedThatFails(t *testing.T) int64 {
	t.Helper()
	for s := int64(0); s < 1000; s++ {
		if task.Decide(s).ShouldFail {
			return s
		}
	}
	t.Fatalf("no failing seed found")
	return 0
}

// seedThatSucceeds returns a seed whose Decide(seed).ShouldFail is false.
func seedThatSucceeds(t *testing.T) int64 {
	t.Helper()
	for s := int64(0); s < 1000; s++ {
		if !task.Decide(s).ShouldFail {
			return s
		}
	}
	t.Fatalf("no succeeding seed found")
	return 0
}

// setup creates a store, a run, and a single task with the given seed, and
// returns a scheduler with the given per-attempt timeout.
func setup(t *testing.T, seed int64, attemptTimeout time.Duration) (*Scheduler, *store.Store, *task.Task) {
	t.Helper()
	s := store.New()
	rID := s.NextRunID()
	r := run.New(rID, "demo", seed, 1, 1)
	tk := task.New(rID+"-0", seed)
	r.TaskIDs = []string{tk.ID}
	s.CreateRun(r, []*task.Task{tk})

	sc := New(s)
	sc.attemptTimeout = attemptTimeout
	return sc, s, tk
}

func TestRunTaskWithRetry_AllTimeouts(t *testing.T) {
	sc, st, tk := setup(t, 1, 20*time.Millisecond)

	ok := sc.runTaskWithRetry(context.Background(), tk)
	if ok {
		t.Fatalf("expected false on persistent timeout")
	}
	got := st.GetTask(tk.ID)
	if got.Status != task.StatusFailed {
		t.Fatalf("expected status failed, got %q", got.Status)
	}
	if got.Error == "" {
		t.Fatalf("expected non-empty error")
	}
}

// TestRunTaskWithRetry_ParentCancelled: when the parent ctx is already
// cancelled, we stop after the first attempt fails.
func TestRunTaskWithRetry_ParentCancelled(t *testing.T) {
	sc, st, tk := setup(t, 1, 20*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	ok := sc.runTaskWithRetry(ctx, tk)
	if ok {
		t.Fatalf("expected false when parent ctx cancelled")
	}
	if st.GetTask(tk.ID).Status != task.StatusFailed {
		t.Fatalf("expected failed status")
	}
}

// TestRunTaskWithRetry_Success runs a seed that Decide says will succeed,
// with an attempt timeout larger than the 10s max duration. Gated by -short.
func TestRunTaskWithRetry_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping long success test in -short mode")
	}

	seed := seedThatSucceeds(t)
	sc, st, tk := setup(t, seed, 15*time.Second)

	if ok := sc.runTaskWithRetry(context.Background(), tk); !ok {
		t.Fatalf("expected success for seed %d", seed)
	}
	got := st.GetTask(tk.ID)
	if got.Status != task.StatusCompleted {
		t.Fatalf("expected completed, got %q", got.Status)
	}
	if got.Result != task.Decide(seed).Result {
		t.Fatalf("result mismatch: got %q want %q", got.Result, task.Decide(seed).Result)
	}
}

// TestRunTaskWithRetry_FailureSeedFailsTwice uses a seed that Decide marks as
// failing, with a long timeout so duration isn't the cause. After both the
// initial attempt and the retry return the failure error, the task is failed.
// Gated by -short because it waits 2-10s per attempt.
func TestRunTaskWithRetry_FailureSeedFailsTwice(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping long failure test in -short mode")
	}

	seed := seedThatFails(t)
	sc, st, tk := setup(t, seed, 15*time.Second)

	if ok := sc.runTaskWithRetry(context.Background(), tk); ok {
		t.Fatalf("expected false for failing seed")
	}
	if st.GetTask(tk.ID).Status != task.StatusFailed {
		t.Fatalf("expected failed status")
	}
}

// assert seedThatFails is used (silence unused-import lint in -short).
var _ = seedThatFails

// setupRun creates a run + tasks (one per seed) and returns the scheduler.
func setupRun(t *testing.T, seeds []int64, maxConcurrency int, attemptTimeout time.Duration) (*Scheduler, *store.Store, *run.Run) {
	t.Helper()
	s := store.New()
	rID := s.NextRunID()
	r := run.New(rID, "demo", 0, len(seeds), maxConcurrency)
	tasks := make([]*task.Task, len(seeds))
	for i, seed := range seeds {
		tasks[i] = task.New(rID+"-"+itoa(i), seed)
		r.TaskIDs = append(r.TaskIDs, tasks[i].ID)
	}
	s.CreateRun(r, tasks)

	sc := New(s)
	sc.attemptTimeout = attemptTimeout
	return sc, s, r
}

func itoa(i int) string {
	// tiny int-to-string without strconv import clutter.
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	buf := [20]byte{}
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

func TestExecute_MissingRun(t *testing.T) {
	s := store.New()
	sc := New(s)
	sc.execute(context.Background(), "nope")
}

func TestExecute_EmptyTasks(t *testing.T) {
	s := store.New()
	rID := s.NextRunID()
	r := run.New(rID, "demo", 0, 0, 1)
	s.CreateRun(r, nil)

	sc := New(s)
	sc.execute(context.Background(), rID)

	if got := s.GetRun(rID).Status; got != run.StatusCompleted {
		t.Fatalf("expected run completed, got %q", got)
	}
}

func TestExecute_AllFailViaTinyTimeout(t *testing.T) {
	sc, s, r := setupRun(t, []int64{1, 2, 3}, 2, 20*time.Millisecond)
	sc.execute(context.Background(), r.ID)

	if got := s.GetRun(r.ID).Status; got != run.StatusFailed {
		t.Fatalf("expected run failed, got %q", got)
	}
	for _, tk := range s.TasksByRun(r.ID) {
		if tk.Status != task.StatusFailed {
			t.Fatalf("task %s: expected failed, got %q", tk.ID, tk.Status)
		}
	}
}

func TestExecute_AllSucceed(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping long success test in -short mode")
	}
	s1 := seedThatSucceeds(t)
	s2 := seedThatSucceeds(t) // same seed is fine; Decide is pure
	sc, s, r := setupRun(t, []int64{s1, s2}, 2, 15*time.Second)

	sc.execute(context.Background(), r.ID)

	if got := s.GetRun(r.ID).Status; got != run.StatusCompleted {
		t.Fatalf("expected run completed, got %q", got)
	}
	for _, tk := range s.TasksByRun(r.ID) {
		if tk.Status != task.StatusCompleted {
			t.Fatalf("task %s: expected completed, got %q", tk.ID, tk.Status)
		}
		if tk.Result == "" {
			t.Fatalf("task %s: expected non-empty result", tk.ID)
		}
	}
}

// TestExecute_MixedOutcome: one succeeding + one failing seed → run failed,
// mixed task statuses. Gated by -short.
func TestExecute_MixedOutcome(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping long mixed test in -short mode")
	}
	okSeed := seedThatSucceeds(t)
	failSeed := seedThatFails(t)
	sc, s, r := setupRun(t, []int64{okSeed, failSeed}, 2, 15*time.Second)

	sc.execute(context.Background(), r.ID)

	if got := s.GetRun(r.ID).Status; got != run.StatusFailed {
		t.Fatalf("expected run failed, got %q", got)
	}

	var nComp, nFail int
	for _, tk := range s.TasksByRun(r.ID) {
		switch tk.Status {
		case task.StatusCompleted:
			nComp++
		case task.StatusFailed:
			nFail++
		}
	}
	if nComp != 1 || nFail != 1 {
		t.Fatalf("expected 1 completed + 1 failed, got completed=%d failed=%d", nComp, nFail)
	}
}
