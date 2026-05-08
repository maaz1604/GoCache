package store

import (
	"sync"
	"time"
)

// CacheEntry represents a value with optional expiration
type CacheEntry struct {
	Value    string
	ExpireAt time.Time
	HasTTL   bool
}

// KeyValueStore is a thread-safe in-memory key-value store with TTL support
type KeyValueStore struct {
	data     map[string]CacheEntry
	mu       sync.RWMutex
	stopChan chan struct{}
	stopped  bool
}

// NewKeyValueStore creates a new key-value store
func NewKeyValueStore() *KeyValueStore {
	return &KeyValueStore{
		data:     make(map[string]CacheEntry),
		stopChan: make(chan struct{}),
	}
}

// Start begins the background cleanup goroutine
func (s *KeyValueStore) Start(cleanupInterval time.Duration) {
	go s.cleanupLoop(cleanupInterval)
}

// Stop halts the background cleanup goroutine
func (s *KeyValueStore) Stop() {
	s.mu.Lock()
	if !s.stopped {
		s.stopped = true
		close(s.stopChan)
	}
	s.mu.Unlock()
}

// cleanupLoop periodically removes expired entries
func (s *KeyValueStore) cleanupLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.cleanupExpired()
		case <-s.stopChan:
			return
		}
	}
}

// cleanupExpired removes all expired entries
func (s *KeyValueStore) cleanupExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for key, entry := range s.data {
		if entry.HasTTL && now.After(entry.ExpireAt) {
			delete(s.data, key)
		}
	}
}

// Set stores a key-value pair without expiration
func (s *KeyValueStore) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = CacheEntry{
		Value:  value,
		HasTTL: false,
	}
}

// SetWithTTL stores a key-value pair with a time-to-live duration
func (s *KeyValueStore) SetWithTTL(key, value string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = CacheEntry{
		Value:    value,
		ExpireAt: time.Now().Add(ttl),
		HasTTL:   true,
	}
}

// Get retrieves a value by key, returning empty string and false if not found or expired
func (s *KeyValueStore) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, exists := s.data[key]
	if !exists {
		return "", false
	}

	// Check if expired
	if entry.HasTTL && time.Now().After(entry.ExpireAt) {
		return "", false
	}

	return entry.Value, true
}

// Delete removes a key from the store
func (s *KeyValueStore) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
}

// Size returns the number of entries (including potentially expired ones)
func (s *KeyValueStore) Size() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

// Keys returns all keys (including potentially expired ones)
func (s *KeyValueStore) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0, len(s.data))
	for k := range s.data {
		keys = append(keys, k)
	}
	return keys
}

// Clear removes all entries from the store
func (s *KeyValueStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = make(map[string]CacheEntry)
}
