package cluster

import (
	"context"
	"sync"
	"time"

	pb "github.com/Manjeet2001/GoCache/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// NodePool manages gRPC connections to cluster nodes
type NodePool struct {
	connections map[string]*NodeConnection
	mu          sync.RWMutex
	timeout     time.Duration
}

// NodeConnection represents a connection to a single node
type NodeConnection struct {
	Address string
	conn    *grpc.ClientConn
	client  pb.KeyValueServiceClient
	mu      sync.Mutex
}

// NewNodePool creates a new node connection pool
func NewNodePool(timeout time.Duration) *NodePool {
	return &NodePool{
		connections: make(map[string]*NodeConnection),
		timeout:     timeout,
	}
}

// GetClient returns a gRPC client for the given node address
func (p *NodePool) GetClient(address string) (pb.KeyValueServiceClient, error) {
	p.mu.RLock()
	nodeConn, exists := p.connections[address]
	p.mu.RUnlock()

	if exists {
		client, err := nodeConn.getOrCreateClient()
		if err == nil {
			return client, nil
		}
		// Connection failed, try to recreate
	}

	// Create new connection
	p.mu.Lock()
	defer p.mu.Unlock()

	// Double-check after acquiring write lock
	if nodeConn, exists := p.connections[address]; exists {
		client, err := nodeConn.getOrCreateClient()
		if err == nil {
			return client, nil
		}
	}

	nodeConn = &NodeConnection{Address: address}
	client, err := nodeConn.getOrCreateClient()
	if err != nil {
		return nil, err
	}

	p.connections[address] = nodeConn
	return client, nil
}

// getOrCreateClient lazily creates a connection
func (nc *NodeConnection) getOrCreateClient() (pb.KeyValueServiceClient, error) {
	nc.mu.Lock()
	defer nc.mu.Unlock()

	if nc.client != nil {
		return nc.client, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, nc.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, err
	}

	nc.conn = conn
	nc.client = pb.NewKeyValueServiceClient(conn)
	return nc.client, nil
}

// RemoveConnection closes and removes a connection
func (p *NodePool) RemoveConnection(address string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if nodeConn, exists := p.connections[address]; exists {
		nodeConn.close()
		delete(p.connections, address)
	}
}

// close closes the connection
func (nc *NodeConnection) close() {
	nc.mu.Lock()
	defer nc.mu.Unlock()

	if nc.conn != nil {
		nc.conn.Close()
		nc.conn = nil
		nc.client = nil
	}
}

// Close closes all connections in the pool
func (p *NodePool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, nodeConn := range p.connections {
		nodeConn.close()
	}
	p.connections = make(map[string]*NodeConnection)
}

// HealthCheck checks if a connection is healthy
func (p *NodePool) HealthCheck(address string) bool {
	client, err := p.GetClient(address)
	if err != nil {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Try a simple operation to verify connection
	_, err = client.GetClusterInfo(ctx, &pb.ClusterInfoRequest{})
	return err == nil
}
