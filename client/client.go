package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	pb "github.com/Manjeet2001/GoCache/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	address := flag.String("addr", "localhost:50051", "Server address")
	flag.Parse()

	conn, err := grpc.Dial(*address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewKeyValueServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Println("=== GoCache Client Demo ===")
	fmt.Println()

	// Test basic Set operation
	fmt.Println("1. Testing Set operation...")
	setResp, err := client.Set(ctx, &pb.SetRequest{
		Key:   "hello",
		Value: "world",
	})
	if err != nil {
		log.Fatalf("Set failed: %v", err)
	}
	fmt.Printf("   Set 'hello' = 'world': success=%v\n", setResp.Success)

	// Test Get operation
	fmt.Println("2. Testing Get operation...")
	getResp, err := client.Get(ctx, &pb.GetRequest{Key: "hello"})
	if err != nil {
		log.Fatalf("Get failed: %v", err)
	}
	fmt.Printf("   Get 'hello': value='%s', found=%v\n", getResp.Value, getResp.Found)

	// Test Set with TTL
	fmt.Println("3. Testing Set with TTL (5 seconds)...")
	setResp, err = client.Set(ctx, &pb.SetRequest{
		Key:        "temporary",
		Value:      "expires-soon",
		TtlSeconds: 5,
	})
	if err != nil {
		log.Fatalf("Set with TTL failed: %v", err)
	}
	fmt.Printf("   Set 'temporary' with TTL: success=%v\n", setResp.Success)

	// Verify TTL key exists
	getResp, err = client.Get(ctx, &pb.GetRequest{Key: "temporary"})
	if err != nil {
		log.Fatalf("Get failed: %v", err)
	}
	fmt.Printf("   Get 'temporary' immediately: value='%s', found=%v\n", getResp.Value, getResp.Found)

	// Test Delete operation
	fmt.Println("4. Testing Delete operation...")
	deleteResp, err := client.Delete(ctx, &pb.DeleteRequest{Key: "hello"})
	if err != nil {
		log.Fatalf("Delete failed: %v", err)
	}
	fmt.Printf("   Delete 'hello': success=%v\n", deleteResp.Success)

	// Verify deleted
	getResp, err = client.Get(ctx, &pb.GetRequest{Key: "hello"})
	if err != nil {
		log.Fatalf("Get failed: %v", err)
	}
	fmt.Printf("   Get 'hello' after delete: found=%v\n", getResp.Found)

	// Test Cluster Info
	fmt.Println("5. Testing GetClusterInfo...")
	clusterInfo, err := client.GetClusterInfo(ctx, &pb.ClusterInfoRequest{})
	if err != nil {
		log.Fatalf("GetClusterInfo failed: %v", err)
	}
	fmt.Printf("   Cluster has %d node(s):\n", clusterInfo.NodeCount)
	for _, node := range clusterInfo.Nodes {
		fmt.Printf("     - ID: %s, Address: %s\n", node.Id, node.Address)
	}

	// Test Add Node
	fmt.Println("6. Testing AddNode...")
	nodeResp, err := client.AddNode(ctx, &pb.NodeRequest{Address: "localhost:50052"})
	if err != nil {
		log.Fatalf("AddNode failed: %v", err)
	}
	fmt.Printf("   AddNode 'localhost:50052': success=%v\n", nodeResp.Success)

	// Verify cluster info again
	clusterInfo, err = client.GetClusterInfo(ctx, &pb.ClusterInfoRequest{})
	if err != nil {
		log.Fatalf("GetClusterInfo failed: %v", err)
	}
	fmt.Printf("   Cluster now has %d node(s)\n", clusterInfo.NodeCount)

	// Test Bulk Set (streaming)
	fmt.Println("7. Testing BulkSet (streaming)...")
	bulkStream, err := client.BulkSet(ctx)
	if err != nil {
		log.Fatalf("BulkSet failed: %v", err)
	}

	for i := 0; i < 100; i++ {
		err := bulkStream.Send(&pb.SetRequest{
			Key:   fmt.Sprintf("bulk-key-%d", i),
			Value: fmt.Sprintf("bulk-value-%d", i),
		})
		if err != nil {
			log.Fatalf("BulkSet send failed: %v", err)
		}
	}

	bulkResp, err := bulkStream.CloseAndRecv()
	if err != nil {
		log.Fatalf("BulkSet close failed: %v", err)
	}
	fmt.Printf("   BulkSet 100 keys: success=%d, failed=%d\n", bulkResp.SuccessCount, bulkResp.FailedCount)

	// Test Bulk Get (streaming)
	fmt.Println("8. Testing BulkGet (streaming)...")
	bulkGetStream, err := client.BulkGet(ctx)
	if err != nil {
		log.Fatalf("BulkGet failed: %v", err)
	}

	// Send all get requests
	go func() {
		for i := 0; i < 10; i++ {
			bulkGetStream.Send(&pb.GetRequest{Key: fmt.Sprintf("bulk-key-%d", i)})
		}
		bulkGetStream.CloseSend()
	}()

	// Receive responses
	foundCount := 0
	for {
		resp, err := bulkGetStream.Recv()
		if err != nil {
			break
		}
		if resp.Found {
			foundCount++
		}
	}
	fmt.Printf("   BulkGet 10 keys: found=%d\n", foundCount)

	fmt.Println()
	fmt.Println("=== Demo Complete ===")
}
