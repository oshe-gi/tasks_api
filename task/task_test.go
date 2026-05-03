package task

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNewDefaults(t *testing.T) {
	tk := New("t1", 42)
	if tk.ID != "t1" {
		t.Fatalf("expected id t1, got %q", tk.ID)
	}
	if tk.Seed != 42 {
		t.Fatalf("expected seed 42, got %d", tk.Seed)
	}
	if tk.Status != StatusPending {
		t.Fatalf("expected status pending, got %q", tk.Status)
	}
}

func TestPerformRespectsCancellation(t *testing.T) {
	tk := New("tc", 1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	start := time.Now()
	_, err := tk.Perform(ctx)
	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("Perform did not abort promptly on cancel; elapsed=%v", elapsed)
	}
}

func TestPerformRespectsDeadline(t *testing.T) {
	tk := New("td", 1)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := tk.Perform(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
}

// TestPerformDeterministic runs Perform twice with the same seed and asserts
// identical outcomes. Takes 2-10s; skipped under -short.
func TestPerformDeterministic(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping long deterministic test in -short mode")
	}

	const seed int64 = 7
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type out struct {
		res string
		err error
	}
	var wg sync.WaitGroup
	results := make([]out, 2)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			tk := New("t", seed)
			r, e := tk.Perform(ctx)
			results[i] = out{r, e}
		}(i)
	}
	wg.Wait()

	a, b := results[0], results[1]
	if a.res != b.res {
		t.Fatalf("non-deterministic result: %q vs %q", a.res, b.res)
	}
	if (a.err == nil) != (b.err == nil) {
		t.Fatalf("non-deterministic error: %v vs %v", a.err, b.err)
	}
	if a.err == nil && !strings.HasPrefix(a.res, "ok-") {
		t.Fatalf("expected ok- prefix on success, got %q", a.res)
	}
}
