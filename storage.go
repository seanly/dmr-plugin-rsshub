package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Storage manages subscriptions persistence.
type Storage struct {
	mu   sync.RWMutex
	path string
	data *storageData
}

type storageData struct {
	Subscriptions []*Subscription `json:"subscriptions"`
}

// NewStorage creates a new Storage instance.
func NewStorage(path string) (*Storage, error) {
	s := &Storage{
		path: path,
		data: &storageData{
			Subscriptions: make([]*Subscription, 0),
		},
	}

	// Create parent directory if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create directory: %w", err)
	}

	// Load existing data if file exists
	if _, err := os.Stat(path); err == nil {
		if err := s.load(); err != nil {
			return nil, fmt.Errorf("load: %w", err)
		}
	}

	return s, nil
}

func (s *Storage) load() error {
	b, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}

	var data storageData
	if err := json.Unmarshal(b, &data); err != nil {
		return err
	}

	s.data = &data
	return nil
}

func (s *Storage) save() error {
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.path, b, 0644)
}

// List returns all subscriptions.
func (s *Storage) List() []*Subscription {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Subscription, len(s.data.Subscriptions))
	copy(result, s.data.Subscriptions)
	return result
}

// Get returns a subscription by ID.
func (s *Storage) Get(id string) *Subscription {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, sub := range s.data.Subscriptions {
		if sub.ID == id {
			return sub
		}
	}
	return nil
}

// Add adds a new subscription.
func (s *Storage) Add(sub *Subscription) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check for duplicate ID
	for _, existing := range s.data.Subscriptions {
		if existing.ID == sub.ID {
			return fmt.Errorf("subscription %q already exists", sub.ID)
		}
	}

	s.data.Subscriptions = append(s.data.Subscriptions, sub)
	return s.save()
}

// Update updates an existing subscription.
func (s *Storage) Update(sub *Subscription) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, existing := range s.data.Subscriptions {
		if existing.ID == sub.ID {
			s.data.Subscriptions[i] = sub
			return s.save()
		}
	}

	return fmt.Errorf("subscription %q not found", sub.ID)
}

// Delete removes a subscription by ID.
func (s *Storage) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, sub := range s.data.Subscriptions {
		if sub.ID == id {
			s.data.Subscriptions = append(s.data.Subscriptions[:i], s.data.Subscriptions[i+1:]...)
			return s.save()
		}
	}

	return fmt.Errorf("subscription %q not found", id)
}
