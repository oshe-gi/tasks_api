package server

import "sync"

type Store struct {
	mu    sync.RWMutex
	runs  map[string]*Run
	tasks map[string]*Task
}

func NewStore() *Store {
	return &Store{
		runs:  make(map[string]*Run),
		tasks: make(map[string]*Task),
	}
}
