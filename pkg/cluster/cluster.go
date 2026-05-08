package cluster

import (
	"fmt"
	"hash/crc32"
	"sort"
	"sync"
)

const (
	DefaultReplicas = 150
)

type Node struct {
	ID      string
	Address string
}

type ConsistentHash struct {
	nodes     map[uint32]Node
	sortedIDs []uint32
	nodeSet   map[string]bool // Track physical nodes
	replicas  int
	mu        sync.RWMutex
}

func NewConsistentHash() *ConsistentHash {
	return NewConsistentHashWithReplicas(DefaultReplicas)
}

func NewConsistentHashWithReplicas(replicas int) *ConsistentHash {
	return &ConsistentHash{
		nodes:    make(map[uint32]Node),
		nodeSet:  make(map[string]bool),
		replicas: replicas,
	}
}

func (ch *ConsistentHash) HashKey(key string) uint32 {
	return crc32.ChecksumIEEE([]byte(key))
}

// virtualKey generates a unique key for a virtual node
func (ch *ConsistentHash) virtualKey(nodeID string, replica int) string {
	return fmt.Sprintf("%s#%d", nodeID, replica)
}

func (ch *ConsistentHash) AddNode(node Node) {
	ch.mu.Lock()
	defer ch.mu.Unlock()

	// Check if node already exists
	if ch.nodeSet[node.ID] {
		return
	}

	ch.nodeSet[node.ID] = true

	// Add virtual nodes
	for i := 0; i < ch.replicas; i++ {
		virtualKey := ch.virtualKey(node.ID, i)
		hash := ch.HashKey(virtualKey)
		ch.nodes[hash] = node
		ch.sortedIDs = append(ch.sortedIDs, hash)
	}

	sort.Slice(ch.sortedIDs, func(i, j int) bool {
		return ch.sortedIDs[i] < ch.sortedIDs[j]
	})
}

func (ch *ConsistentHash) GetNode(key string) (Node, bool) {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	if len(ch.sortedIDs) == 0 {
		return Node{}, false
	}

	keyHash := ch.HashKey(key)
	idx := sort.Search(len(ch.sortedIDs), func(i int) bool {
		return ch.sortedIDs[i] >= keyHash
	})

	// Wrap around to first node if beyond the ring
	if idx == len(ch.sortedIDs) {
		idx = 0
	}

	return ch.nodes[ch.sortedIDs[idx]], true
}

func (ch *ConsistentHash) RemoveNode(nodeID string) {
	ch.mu.Lock()
	defer ch.mu.Unlock()

	if !ch.nodeSet[nodeID] {
		return
	}

	delete(ch.nodeSet, nodeID)

	// Remove all virtual nodes
	for i := 0; i < ch.replicas; i++ {
		virtualKey := ch.virtualKey(nodeID, i)
		hash := ch.HashKey(virtualKey)
		delete(ch.nodes, hash)
	}

	// Rebuild sorted IDs
	ch.sortedIDs = make([]uint32, 0, len(ch.nodes))
	for hash := range ch.nodes {
		ch.sortedIDs = append(ch.sortedIDs, hash)
	}
	sort.Slice(ch.sortedIDs, func(i, j int) bool {
		return ch.sortedIDs[i] < ch.sortedIDs[j]
	})
}

// GetAllNodes returns all physical nodes in the cluster
func (ch *ConsistentHash) GetAllNodes() []Node {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	seen := make(map[string]bool)
	var nodes []Node

	for _, node := range ch.nodes {
		if !seen[node.ID] {
			seen[node.ID] = true
			nodes = append(nodes, node)
		}
	}

	return nodes
}

// NodeCount returns the number of physical nodes
func (ch *ConsistentHash) NodeCount() int {
	ch.mu.RLock()
	defer ch.mu.RUnlock()
	return len(ch.nodeSet)
}

// IsEmpty returns true if no nodes are in the ring
func (ch *ConsistentHash) IsEmpty() bool {
	ch.mu.RLock()
	defer ch.mu.RUnlock()
	return len(ch.nodeSet) == 0
}
