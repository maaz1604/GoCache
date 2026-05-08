package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"time"

	"github.com/Manjeet2001/GoCache/pkg/cluster"
	"github.com/Manjeet2001/GoCache/pkg/config"
	"github.com/Manjeet2001/GoCache/pkg/metrics"
	"github.com/Manjeet2001/GoCache/pkg/store"
	pb "github.com/Manjeet2001/GoCache/proto"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedKeyValueServiceServer
	store    *store.KeyValueStore
	cluster  *cluster.ConsistentHash
	nodePool *cluster.NodePool
	metrics  *metrics.Metrics
	config   *config.Config
}

func newServer(cfg *config.Config) *server {
	s := &server{
		store:    store.NewKeyValueStore(),
		cluster:  cluster.NewConsistentHashWithReplicas(cfg.Replicas),
		nodePool: cluster.NewNodePool(cfg.ConnectionTimeout),
		metrics:  metrics.New(),
		config:   cfg,
	}

	// Start TTL cleanup
	s.store.Start(cfg.TTLCleanupInterval)

	// Add self as a node
	s.cluster.AddNode(cluster.Node{
		ID:      cfg.NodeID,
		Address: cfg.NodeAddr,
	})

	return s
}

// isLocalNode checks if a key should be handled by this node
func (s *server) isLocalNode(key string) bool {
	node, ok := s.cluster.GetNode(key)
	if !ok {
		return true // No nodes, handle locally
	}
	return node.Address == s.config.NodeAddr
}

// forwardSet forwards a Set request to the appropriate node
func (s *server) forwardSet(ctx context.Context, req *pb.SetRequest) (*pb.SetResponse, error) {
	node, ok := s.cluster.GetNode(req.Key)
	if !ok {
		return &pb.SetResponse{Success: false, Error: "No nodes available"}, nil
	}

	client, err := s.nodePool.GetClient(node.Address)
	if err != nil {
		return &pb.SetResponse{Success: false, Error: fmt.Sprintf("Failed to connect to node %s: %v", node.Address, err)}, nil
	}

	return client.Set(ctx, req)
}

// forwardGet forwards a Get request to the appropriate node
func (s *server) forwardGet(ctx context.Context, req *pb.GetRequest) (*pb.GetResponse, error) {
	node, ok := s.cluster.GetNode(req.Key)
	if !ok {
		return &pb.GetResponse{Found: false}, nil
	}

	client, err := s.nodePool.GetClient(node.Address)
	if err != nil {
		return &pb.GetResponse{Found: false}, nil
	}

	return client.Get(ctx, req)
}

// forwardDelete forwards a Delete request to the appropriate node
func (s *server) forwardDelete(ctx context.Context, req *pb.DeleteRequest) (*pb.DeleteResponse, error) {
	node, ok := s.cluster.GetNode(req.Key)
	if !ok {
		return &pb.DeleteResponse{Success: false}, nil
	}

	client, err := s.nodePool.GetClient(node.Address)
	if err != nil {
		return &pb.DeleteResponse{Success: false}, nil
	}

	return client.Delete(ctx, req)
}

func (s *server) Set(ctx context.Context, req *pb.SetRequest) (*pb.SetResponse, error) {
	start := time.Now()
	defer func() {
		s.metrics.RecordSet(time.Since(start))
	}()

	// Forward to correct node if not local
	if !s.isLocalNode(req.Key) {
		return s.forwardSet(ctx, req)
	}

	// Handle locally
	if req.TtlSeconds > 0 {
		s.store.SetWithTTL(req.Key, req.Value, time.Duration(req.TtlSeconds)*time.Second)
	} else {
		s.store.Set(req.Key, req.Value)
	}

	return &pb.SetResponse{Success: true}, nil
}

func (s *server) Get(ctx context.Context, req *pb.GetRequest) (*pb.GetResponse, error) {
	start := time.Now()

	// Forward to correct node if not local
	if !s.isLocalNode(req.Key) {
		resp, err := s.forwardGet(ctx, req)
		s.metrics.RecordGet(resp != nil && resp.Found, time.Since(start))
		return resp, err
	}

	// Handle locally
	value, found := s.store.Get(req.Key)
	s.metrics.RecordGet(found, time.Since(start))

	return &pb.GetResponse{
		Key:   req.Key,
		Value: value,
		Found: found,
	}, nil
}

func (s *server) Delete(ctx context.Context, req *pb.DeleteRequest) (*pb.DeleteResponse, error) {
	start := time.Now()
	defer func() {
		s.metrics.RecordDelete(time.Since(start))
	}()

	// Forward to correct node if not local
	if !s.isLocalNode(req.Key) {
		return s.forwardDelete(ctx, req)
	}

	// Handle locally
	s.store.Delete(req.Key)
	return &pb.DeleteResponse{Success: true}, nil
}

// BulkSet handles streaming Set requests
func (s *server) BulkSet(stream pb.KeyValueService_BulkSetServer) error {
	var successCount, failedCount int32
	var errors []string

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&pb.BulkSetResponse{
				SuccessCount: successCount,
				FailedCount:  failedCount,
				Errors:       errors,
			})
		}
		if err != nil {
			return err
		}

		// Process each set request
		resp, err := s.Set(stream.Context(), req)
		if err != nil {
			failedCount++
			errors = append(errors, fmt.Sprintf("key=%s: %v", req.Key, err))
		} else if resp.Success {
			successCount++
		} else {
			failedCount++
			if resp.Error != "" {
				errors = append(errors, fmt.Sprintf("key=%s: %s", req.Key, resp.Error))
			}
		}
	}
}

// BulkGet handles streaming Get requests and returns streaming responses
func (s *server) BulkGet(stream pb.KeyValueService_BulkGetServer) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		// Process and send response
		resp, err := s.Get(stream.Context(), req)
		if err != nil {
			return err
		}

		if err := stream.Send(resp); err != nil {
			return err
		}
	}
}

func (s *server) AddNode(ctx context.Context, req *pb.NodeRequest) (*pb.NodeResponse, error) {
	node := cluster.Node{
		ID:      req.Address,
		Address: req.Address,
	}
	s.cluster.AddNode(node)
	log.Printf("Added node: %s", req.Address)
	return &pb.NodeResponse{Success: true}, nil
}

func (s *server) RemoveNode(ctx context.Context, req *pb.NodeRequest) (*pb.NodeResponse, error) {
	s.cluster.RemoveNode(req.Address)
	s.nodePool.RemoveConnection(req.Address)
	log.Printf("Removed node: %s", req.Address)
	return &pb.NodeResponse{Success: true}, nil
}

func (s *server) GetClusterInfo(ctx context.Context, req *pb.ClusterInfoRequest) (*pb.ClusterInfoResponse, error) {
	nodes := s.cluster.GetAllNodes()
	nodeInfos := make([]*pb.NodeInfo, len(nodes))

	for i, n := range nodes {
		nodeInfos[i] = &pb.NodeInfo{
			Id:      n.ID,
			Address: n.Address,
		}
	}

	return &pb.ClusterInfoResponse{
		NodeCount: int32(len(nodes)),
		Nodes:     nodeInfos,
	}, nil
}

// GetMetrics returns the current metrics (not a gRPC method, for internal use)
func (s *server) GetMetrics() metrics.Stats {
	return s.metrics.GetStats()
}

func (s *server) Shutdown() {
	s.store.Stop()
	s.nodePool.Close()
}

func main() {
	cfg := config.LoadFromEnv()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	srv := newServer(cfg)

	pb.RegisterKeyValueServiceServer(grpcServer, srv)

	log.Printf("GoCache server starting on :%d (Node: %s, Replicas: %d)",
		cfg.Port, cfg.NodeID, cfg.Replicas)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
