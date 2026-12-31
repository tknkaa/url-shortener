package store

import (
	"context"
	"sync"
)

type memoryStore struct {
	mu    sync.RWMutex
	links map[string]string
}

func (s *memoryStore) Save(_ context.Context, code, url string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.links[code] = url
	return nil
}

func (s *memoryStore) Find(_ context.Context, code string) (string, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok := s.links[code]
	return url, ok, nil
}
