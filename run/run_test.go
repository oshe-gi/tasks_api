package run

import "testing"

func TestNewDefaults(t *testing.T) {
	r := New("r1", "demo", 42, 5, 3)
	if r.ID != "r1" {
		t.Fatalf("expected id r1, got %q", r.ID)
	}
	if r.Scenario != "demo" {
		t.Fatalf("expected scenario demo, got %q", r.Scenario)
	}
	if r.Seed != 42 {
		t.Fatalf("expected seed 42, got %d", r.Seed)
	}
	if r.Count != 5 {
		t.Fatalf("expected count 5, got %d", r.Count)
	}
	if r.MaxConcurrency != 3 {
		t.Fatalf("expected max_concurrency 3, got %d", r.MaxConcurrency)
	}
	if r.Status != StatusQueued {
		t.Fatalf("expected status queued, got %q", r.Status)
	}
	if len(r.TaskIDs) != 0 {
		t.Fatalf("expected no task ids, got %v", r.TaskIDs)
	}
}
