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
