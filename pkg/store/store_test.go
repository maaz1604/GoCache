package store

import (
	"testing"
	"time"
)

func TestSetAndGet(t *testing.T) {
	store := NewKeyValueStore()

	store.Set("key1", "value1")
	value, found := store.Get("key1")

	if !found {
		t.Error("Expected key1 to be found")
	}
	if value != "value1" {
		t.Errorf("Expected value1, got %s", value)
	}
}

func TestGetNotFound(t *testing.T) {
	store := NewKeyValueStore()

	_, found := store.Get("nonexistent")
	if found {
		t.Error("Expected key to not be found")
	}
}

func TestDelete(t *testing.T) {
	store := NewKeyValueStore()

	store.Set("key1", "value1")
	store.Delete("key1")

	_, found := store.Get("key1")
	if found {
		t.Error("Expected key1 to be deleted")
	}
}

func TestSetWithTTL(t *testing.T) {
	store := NewKeyValueStore()

	store.SetWithTTL("key1", "value1", 100*time.Millisecond)

	// Should be found immediately
	value, found := store.Get("key1")
	if !found {
		t.Error("Expected key1 to be found immediately")
	}
	if value != "value1" {
		t.Errorf("Expected value1, got %s", value)
	}

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	// Should not be found after TTL
	_, found = store.Get("key1")
	if found {
		t.Error("Expected key1 to be expired")
	}
}

func TestOverwriteWithTTL(t *testing.T) {
	store := NewKeyValueStore()

	// Set with TTL
	store.SetWithTTL("key1", "value1", 50*time.Millisecond)

	// Overwrite without TTL
	store.Set("key1", "value2")

	// Wait past original TTL
	time.Sleep(100 * time.Millisecond)

	// Should still be found (overwrite removed TTL)
	value, found := store.Get("key1")
	if !found {
		t.Error("Expected key1 to be found after TTL overwrite")
	}
	if value != "value2" {
		t.Errorf("Expected value2, got %s", value)
	}
}

func TestBackgroundCleanup(t *testing.T) {
	store := NewKeyValueStore()
	store.Start(50 * time.Millisecond) // Fast cleanup for testing
	defer store.Stop()

	store.SetWithTTL("key1", "value1", 25*time.Millisecond)
	store.Set("key2", "value2") // No TTL

	// Wait for cleanup
	time.Sleep(100 * time.Millisecond)

	// key1 should be removed by cleanup
	if store.Size() != 1 {
		t.Errorf("Expected 1 entry after cleanup, got %d", store.Size())
	}

	// key2 should still exist
	_, found := store.Get("key2")
	if !found {
		t.Error("Expected key2 to still exist")
	}
}

func TestSize(t *testing.T) {
	store := NewKeyValueStore()

	if store.Size() != 0 {
		t.Errorf("Expected size 0, got %d", store.Size())
	}

	store.Set("key1", "value1")
	store.Set("key2", "value2")

	if store.Size() != 2 {
		t.Errorf("Expected size 2, got %d", store.Size())
	}
}

func TestClear(t *testing.T) {
	store := NewKeyValueStore()

	store.Set("key1", "value1")
	store.Set("key2", "value2")
	store.Clear()

	if store.Size() != 0 {
		t.Errorf("Expected size 0 after clear, got %d", store.Size())
	}
}

func TestKeys(t *testing.T) {
	store := NewKeyValueStore()

	store.Set("key1", "value1")
	store.Set("key2", "value2")

	keys := store.Keys()
	if len(keys) != 2 {
		t.Errorf("Expected 2 keys, got %d", len(keys))
	}
}

func TestConcurrentAccess(t *testing.T) {
	store := NewKeyValueStore()
	done := make(chan bool)

	// Concurrent writes
	for i := 0; i < 100; i++ {
		go func(i int) {
			key := "key"
			store.Set(key, "value")
			store.Get(key)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 100; i++ {
		<-done
	}
}

func BenchmarkSet(b *testing.B) {
	store := NewKeyValueStore()
	for i := 0; i < b.N; i++ {
		store.Set("key", "value")
	}
}

func BenchmarkGet(b *testing.B) {
	store := NewKeyValueStore()
	store.Set("key", "value")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store.Get("key")
	}
}

func BenchmarkSetWithTTL(b *testing.B) {
	store := NewKeyValueStore()
	for i := 0; i < b.N; i++ {
		store.SetWithTTL("key", "value", time.Hour)
	}
}
