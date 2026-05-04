package store

import (
	"testing"

	"tasks_api/run"
	"tasks_api/task"
)

func seed(t *testing.T) (*Store, *run.Run, []*task.Task) {
	t.Helper()
	s := New()
	id := s.NextRunID()
	r := run.New(id, "demo", 1, 2, 1)
	tasks := []*task.Task{task.New(id+"-0", 1), task.New(id+"-1", 2)}
	r.TaskIDs = []string{tasks[0].ID, tasks[1].ID}
	s.CreateRun(r, tasks)
	return s, r, tasks
}

func TestNextRunIDMonotonic(t *testing.T) {
	s := New()
	a := s.NextRunID()
	b := s.NextRunID()
	if a == b {
		t.Fatalf("expected distinct ids, got %q %q", a, b)
	}
	if a != "1" || b != "2" {
		t.Fatalf("expected 1,2 got %q,%q", a, b)
	}
}

func TestCreateAndGetRun(t *testing.T) {
	s, r, _ := seed(t)
	got := s.GetRun(r.ID)
	if got == nil || got.ID != r.ID {
		t.Fatalf("GetRun failed: %+v", got)
	}
	if s.GetRun("missing") != nil {
		t.Fatalf("expected nil for missing run")
	}
}

func TestTasksByRunOrder(t *testing.T) {
	s, r, tasks := seed(t)
	got := s.TasksByRun(r.ID)
	if len(got) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(got))
	}
	if got[0].ID != tasks[0].ID || got[1].ID != tasks[1].ID {
		t.Fatalf("task order mismatch: %+v", got)
	}
	if s.TasksByRun("missing") != nil {
		t.Fatalf("expected nil for missing run")
	}
}

func TestUpdateTaskStatus(t *testing.T) {
	s, _, tasks := seed(t)
	s.UpdateTaskStatus(tasks[0].ID, task.StatusRunning)
	if got := tasks[0].Status; got != task.StatusRunning {
		t.Fatalf("expected running, got %q", got)
	}
}

func TestSetTaskResult(t *testing.T) {
	s, _, tasks := seed(t)
	tasks[0].Error = "prev"
	s.SetTaskResult(tasks[0].ID, "ok-123")
	if tasks[0].Status != task.StatusCompleted {
		t.Fatalf("expected completed, got %q", tasks[0].Status)
	}
	if tasks[0].Result != "ok-123" {
		t.Fatalf("expected result ok-123, got %q", tasks[0].Result)
	}
	if tasks[0].Error != "" {
		t.Fatalf("expected error cleared, got %q", tasks[0].Error)
	}
}

func TestSetTaskFailed(t *testing.T) {
	s, _, tasks := seed(t)
	s.SetTaskFailed(tasks[0].ID, "boom")
	if tasks[0].Status != task.StatusFailed {
		t.Fatalf("expected failed, got %q", tasks[0].Status)
	}
	if tasks[0].Error != "boom" {
		t.Fatalf("expected error boom, got %q", tasks[0].Error)
	}
}

func TestUpdateRunStatus(t *testing.T) {
	s, r, _ := seed(t)
	s.UpdateRunStatus(r.ID, run.StatusRunning)
	if r.Status != run.StatusRunning {
		t.Fatalf("expected running, got %q", r.Status)
	}
}

