package cluster

import (
	"fmt"
	"testing"
)

func TestAddNode(t *testing.T) {
	ch := NewConsistentHash()

	node := Node{ID: "node1", Address: "localhost:50051"}
	ch.AddNode(node)

	if ch.NodeCount() != 1 {
		t.Errorf("Expected 1 node, got %d", ch.NodeCount())
	}

	// Adding the same node again should not increase count
	ch.AddNode(node)
	if ch.NodeCount() != 1 {
		t.Errorf("Expected 1 node after duplicate add, got %d", ch.NodeCount())
	}
}

func TestRemoveNode(t *testing.T) {
	ch := NewConsistentHash()

	node1 := Node{ID: "node1", Address: "localhost:50051"}
	node2 := Node{ID: "node2", Address: "localhost:50052"}

	ch.AddNode(node1)
	ch.AddNode(node2)

	if ch.NodeCount() != 2 {
		t.Errorf("Expected 2 nodes, got %d", ch.NodeCount())
	}

	ch.RemoveNode("node1")
	if ch.NodeCount() != 1 {
		t.Errorf("Expected 1 node after removal, got %d", ch.NodeCount())
	}

	// Verify remaining node is node2
	nodes := ch.GetAllNodes()
	if len(nodes) != 1 || nodes[0].ID != "node2" {
		t.Errorf("Expected node2 to remain, got %v", nodes)
	}
}

func TestGetNode(t *testing.T) {
	ch := NewConsistentHash()

	// Empty ring should return false
	_, found := ch.GetNode("test-key")
	if found {
		t.Error("Expected no node found for empty ring")
	}

	node1 := Node{ID: "node1", Address: "localhost:50051"}
	ch.AddNode(node1)

	// Single node should always be returned
	result, found := ch.GetNode("any-key")
	if !found || result.ID != "node1" {
		t.Errorf("Expected node1, got %v", result)
	}
}

func TestConsistentHashDistribution(t *testing.T) {
	ch := NewConsistentHash()

	// Add 3 nodes
	for i := 1; i <= 3; i++ {
		node := Node{
			ID:      fmt.Sprintf("node%d", i),
			Address: fmt.Sprintf("localhost:5005%d", i),
		}
		ch.AddNode(node)
	}

	// Generate many keys and count distribution
	keyCount := 10000
	distribution := make(map[string]int)

	for i := 0; i < keyCount; i++ {
		key := fmt.Sprintf("key-%d", i)
		node, _ := ch.GetNode(key)
		distribution[node.ID]++
	}

	// Each node should get roughly 1/3 of keys (within 20% tolerance)
	expectedPerNode := keyCount / 3
	tolerance := float64(expectedPerNode) * 0.20

	for nodeID, count := range distribution {
		diff := float64(count - expectedPerNode)
		if diff < 0 {
			diff = -diff
		}
		if diff > tolerance {
			t.Errorf("Node %s got %d keys, expected ~%d (tolerance: %.0f)",
				nodeID, count, expectedPerNode, tolerance)
		}
	}
}

func TestConsistencyAfterNodeAddition(t *testing.T) {
	ch := NewConsistentHash()

	// Add 2 nodes
	node1 := Node{ID: "node1", Address: "localhost:50051"}
	node2 := Node{ID: "node2", Address: "localhost:50052"}
	ch.AddNode(node1)
	ch.AddNode(node2)

	// Record key assignments
	keys := make([]string, 1000)
	originalAssignments := make(map[string]string)
	for i := 0; i < 1000; i++ {
		keys[i] = fmt.Sprintf("key-%d", i)
		node, _ := ch.GetNode(keys[i])
		originalAssignments[keys[i]] = node.ID
	}

	// Add a third node
	node3 := Node{ID: "node3", Address: "localhost:50053"}
	ch.AddNode(node3)

	// Count how many keys changed assignment
	changedCount := 0
	for _, key := range keys {
		node, _ := ch.GetNode(key)
		if node.ID != originalAssignments[key] {
			changedCount++
		}
	}

	// With consistent hashing, only ~1/3 of keys should move
	// Allow up to 50% for safety margin
	maxAllowedChange := len(keys) / 2
	if changedCount > maxAllowedChange {
		t.Errorf("Too many keys changed: %d out of %d (max allowed: %d)",
			changedCount, len(keys), maxAllowedChange)
	}

	t.Logf("Keys that changed assignment: %d out of %d (%.1f%%)",
		changedCount, len(keys), float64(changedCount)/float64(len(keys))*100)
}

func TestVirtualNodes(t *testing.T) {
	// Create hash ring with small number of replicas for testing
	ch := NewConsistentHashWithReplicas(10)

	node := Node{ID: "node1", Address: "localhost:50051"}
	ch.AddNode(node)

	// Should have 10 virtual nodes on the ring
	if len(ch.sortedIDs) != 10 {
		t.Errorf("Expected 10 virtual nodes, got %d", len(ch.sortedIDs))
	}
}

func TestGetAllNodes(t *testing.T) {
	ch := NewConsistentHash()

	nodes := ch.GetAllNodes()
	if len(nodes) != 0 {
		t.Errorf("Expected 0 nodes for empty ring, got %d", len(nodes))
	}

	ch.AddNode(Node{ID: "node1", Address: "localhost:50051"})
	ch.AddNode(Node{ID: "node2", Address: "localhost:50052"})
	ch.AddNode(Node{ID: "node3", Address: "localhost:50053"})

	nodes = ch.GetAllNodes()
	if len(nodes) != 3 {
		t.Errorf("Expected 3 nodes, got %d", len(nodes))
	}
}

func BenchmarkGetNode(b *testing.B) {
	ch := NewConsistentHash()

	for i := 1; i <= 10; i++ {
		node := Node{
			ID:      fmt.Sprintf("node%d", i),
			Address: fmt.Sprintf("localhost:5005%d", i),
		}
		ch.AddNode(node)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key-%d", i)
		ch.GetNode(key)
	}
}

func BenchmarkAddNode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ch := NewConsistentHash()
		node := Node{
			ID:      fmt.Sprintf("node%d", i),
			Address: fmt.Sprintf("localhost:5005%d", i),
		}
		ch.AddNode(node)
	}
}
