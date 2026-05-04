package task

import (
	"context"
	"errors"
	"strings"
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
	cancel()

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

// TestDecideDeterministic asserts that Decide(seed) is a pure function:
// the same seed always yields the same decision, across many seeds.
func TestDecideDeterministic(t *testing.T) {
	seeds := []int64{0, 1, 2, 7, 42, 99, 123, 1000, -1, 1 << 32}
	for _, s := range seeds {
		a := Decide(s)
		b := Decide(s)
		if a != b {
			t.Fatalf("Decide(%d) non-deterministic: %+v vs %+v", s, a, b)
		}
	}
}

// TestDecideRanges asserts Decide stays within documented bounds.
func TestDecideRanges(t *testing.T) {
	for s := int64(0); s < 200; s++ {
		d := Decide(s)
		if d.Duration < 2*time.Second || d.Duration > 10*time.Second {
			t.Fatalf("seed %d: duration %v out of [2s,10s]", s, d.Duration)
		}
		if !strings.HasPrefix(d.Result, "ok-") {
			t.Fatalf("seed %d: result %q missing ok- prefix", s, d.Result)
		}
	}
}

// TestDecideDistribution is a sanity check that both branches of ShouldFail
// are reachable — otherwise the retry path would be untestable in integration.
func TestDecideDistribution(t *testing.T) {
	var fails, ok int
	for s := int64(0); s < 200; s++ {
		if Decide(s).ShouldFail {
			fails++
		} else {
			ok++
		}
	}
	if fails == 0 || ok == 0 {
		t.Fatalf("expected both outcomes; got fails=%d ok=%d", fails, ok)
	}
}
