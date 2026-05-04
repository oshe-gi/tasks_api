package store

import (
	"strconv"
	"sync"

	"tasks_api/run"
	"tasks_api/task"
)

type Store struct {
	mu       sync.RWMutex
	runs     map[string]*run.Run
	tasks    map[string]*task.Task
	lastRun  uint64
}

func New() *Store {
	return &Store{
		runs:  make(map[string]*run.Run),
		tasks: make(map[string]*task.Task),
	}
}

// NextRunID returns a fresh, monotonically increasing run id as a string.
func (s *Store) NextRunID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastRun++
	return strconv.FormatUint(s.lastRun, 10)
}

// CreateRun persists a run and all its tasks atomically.
func (s *Store) CreateRun(r *run.Run, tasks []*task.Task) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.runs[r.ID] = r
	for _, t := range tasks {
		s.tasks[t.ID] = t
	}
}

// GetRun returns the run with the given id, or nil if not found.
func (s *Store) GetRun(id string) *run.Run {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.runs[id]
}

// GetTask returns the task with the given id, or nil if not found.
func (s *Store) GetTask(id string) *task.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tasks[id]
}

// UpdateTaskStatus sets a task's status.
func (s *Store) UpdateTaskStatus(id string, status task.Status) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.tasks[id]; ok {
		t.Status = status
	}
}

// SetTaskResult marks a task completed with the given result.
func (s *Store) SetTaskResult(id, result string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.tasks[id]; ok {
		t.Status = task.StatusCompleted
		t.Result = result
		t.Error = ""
	}
}

// SetTaskFailed marks a task failed with the given error message.
func (s *Store) SetTaskFailed(id, errMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.tasks[id]; ok {
		t.Status = task.StatusFailed
		t.Error = errMsg
	}
}

// UpdateRunStatus sets a run's status.
func (s *Store) UpdateRunStatus(id string, status run.Status) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.runs[id]; ok {
		r.Status = status
	}
}

// TasksByRun returns the tasks belonging to a run in the order their IDs
// appear in run.TaskIDs. Returns nil if the run does not exist.
func (s *Store) TasksByRun(runID string) []*task.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	r, ok := s.runs[runID]
	if !ok {
		return nil
	}
	out := make([]*task.Task, 0, len(r.TaskIDs))
	for _, id := range r.TaskIDs {
		if t, ok := s.tasks[id]; ok {
			out = append(out, t)
		}
	}
	return out
}
