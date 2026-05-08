package benchmarks

import (
	"fmt"
	"testing"

	"time"

	"github.com/Manjeet2001/GoCache/pkg/cluster"
	"github.com/Manjeet2001/GoCache/pkg/store"
)

// Benchmark for in-memory store Set operation
func BenchmarkStoreSet(b *testing.B) {
	s := store.NewKeyValueStore()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Set(fmt.Sprintf("key-%d", i), fmt.Sprintf("value-%d", i))
	}
}

// Benchmark for in-memory store Get operation
func BenchmarkStoreGet(b *testing.B) {
	s := store.NewKeyValueStore()

	// Pre-populate
	for i := 0; i < 10000; i++ {
		s.Set(fmt.Sprintf("key-%d", i), fmt.Sprintf("value-%d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Get(fmt.Sprintf("key-%d", i%10000))
	}
}

// Benchmark for store SetWithTTL operation
func BenchmarkStoreSetWithTTL(b *testing.B) {
	s := store.NewKeyValueStore()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.SetWithTTL(fmt.Sprintf("key-%d", i), fmt.Sprintf("value-%d", i), time.Hour)
	}
}

// Benchmark for consistent hash GetNode operation
func BenchmarkConsistentHashGetNode(b *testing.B) {
	ch := cluster.NewConsistentHash()

	// Add 10 nodes
	for i := 0; i < 10; i++ {
		ch.AddNode(cluster.Node{
			ID:      fmt.Sprintf("node-%d", i),
			Address: fmt.Sprintf("localhost:5005%d", i),
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ch.GetNode(fmt.Sprintf("key-%d", i))
	}
}

// Benchmark for consistent hash AddNode operation
func BenchmarkConsistentHashAddNode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ch := cluster.NewConsistentHash()
		ch.AddNode(cluster.Node{
			ID:      fmt.Sprintf("node-%d", i),
			Address: fmt.Sprintf("localhost:5005%d", i),
		})
	}
}

// Benchmark for concurrent Set operations
func BenchmarkConcurrentSet(b *testing.B) {
	s := store.NewKeyValueStore()

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			s.Set(fmt.Sprintf("key-%d", i), fmt.Sprintf("value-%d", i))
			i++
		}
	})
}

// Benchmark for concurrent Get operations
func BenchmarkConcurrentGet(b *testing.B) {
	s := store.NewKeyValueStore()

	// Pre-populate
	for i := 0; i < 10000; i++ {
		s.Set(fmt.Sprintf("key-%d", i), fmt.Sprintf("value-%d", i))
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			s.Get(fmt.Sprintf("key-%d", i%10000))
			i++
		}
	})
}

// Benchmark for mixed read/write operations (80% reads, 20% writes)
func BenchmarkMixedOperations(b *testing.B) {
	s := store.NewKeyValueStore()

	// Pre-populate
	for i := 0; i < 10000; i++ {
		s.Set(fmt.Sprintf("key-%d", i), fmt.Sprintf("value-%d", i))
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			if i%5 == 0 { // 20% writes
				s.Set(fmt.Sprintf("key-%d", i%10000), fmt.Sprintf("value-%d", i))
			} else { // 80% reads
				s.Get(fmt.Sprintf("key-%d", i%10000))
			}
			i++
		}
	})
}

// Benchmark for key distribution across nodes
func BenchmarkKeyDistribution(b *testing.B) {
	ch := cluster.NewConsistentHash()

	// Add 5 nodes
	for i := 0; i < 5; i++ {
		ch.AddNode(cluster.Node{
			ID:      fmt.Sprintf("node-%d", i),
			Address: fmt.Sprintf("localhost:5005%d", i),
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate real workload of determining node for key
		key := fmt.Sprintf("user:%d:session", i)
		ch.GetNode(key)
	}
}
