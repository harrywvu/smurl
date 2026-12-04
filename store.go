package main

import (
	"context"
	"sync"
)

type Store struct {
	mu        sync.RWMutex
	shortURLs map[string]string
}

// initialize the map
func NewStore() *Store {
	return &Store{shortURLs: make(map[string]string)}
}

// create a key-value pair in the store
func (s *Store) Create(c context.Context, code, url string) (bool, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	// check if code already exists = false
	if _, exists := s.shortURLs[code]; exists {
		return false, nil
	}

	// add code in store
	s.shortURLs[code] = url

	return true, nil

}

// returns the original url from the code = true
func (s *Store) Resolve(c context.Context, code string) (string, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	url, exists := s.shortURLs[code]

	return url, exists, nil
}

type LinkStore interface {
	Create(context.Context, string, string) (bool, error)
	Resolve(context.Context, string) (string, bool, error)
}
