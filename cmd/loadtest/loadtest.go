package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	pb "github.com/Manjeet2001/GoCache/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type LoadTestConfig struct {
	Address             string
	Concurrency         int
	OperationsPerClient int
	ReadRatio           float64 // Ratio of reads vs writes (0.0 = all writes, 1.0 = all reads)
}

type LoadTestResult struct {
	TotalOperations   int64
	SuccessOperations int64
	FailedOperations  int64
	TotalDuration     time.Duration
	Latencies         []time.Duration
}

func main() {
	address := flag.String("addr", "localhost:50051", "Server address")
	concurrency := flag.Int("c", 100, "Number of concurrent clients")
	operations := flag.Int("n", 1000, "Operations per client")
	readRatio := flag.Float64("r", 0.8, "Read ratio (0.0-1.0)")
	flag.Parse()

	config := LoadTestConfig{
		Address:             *address,
		Concurrency:         *concurrency,
		OperationsPerClient: *operations,
		ReadRatio:           *readRatio,
	}

	fmt.Println("=== GoCache Load Test ===")
	fmt.Printf("Server:      %s\n", config.Address)
	fmt.Printf("Concurrency: %d clients\n", config.Concurrency)
	fmt.Printf("Operations:  %d per client (%d total)\n", config.OperationsPerClient, config.Concurrency*config.OperationsPerClient)
	fmt.Printf("Read ratio:  %.0f%%\n", config.ReadRatio*100)
	fmt.Println()

	// Pre-populate some data for reads
	fmt.Println("Pre-populating cache with test data...")
	prepopulate(config.Address, 10000)
	fmt.Println()

	// Run load test
	fmt.Println("Starting load test...")
	result := runLoadTest(config)

	// Print results
	printResults(result)
}

func prepopulate(address string, count int) {
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewKeyValueServiceClient(conn)
	ctx := context.Background()

	stream, err := client.BulkSet(ctx)
	if err != nil {
		log.Fatalf("BulkSet failed: %v", err)
	}

	for i := 0; i < count; i++ {
		stream.Send(&pb.SetRequest{
			Key:   fmt.Sprintf("preload-key-%d", i),
			Value: fmt.Sprintf("preload-value-%d", i),
		})
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatalf("BulkSet close failed: %v", err)
	}

	fmt.Printf("Pre-populated %d keys (success: %d, failed: %d)\n", count, resp.SuccessCount, resp.FailedCount)
}

func runLoadTest(config LoadTestConfig) LoadTestResult {
	var totalOps, successOps, failedOps int64
	var allLatencies []time.Duration
	var latencyMu sync.Mutex
	var wg sync.WaitGroup

	start := time.Now()

	for i := 0; i < config.Concurrency; i++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()

			conn, err := grpc.Dial(config.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				log.Printf("Client %d: failed to connect: %v", clientID, err)
				return
			}
			defer conn.Close()

			client := pb.NewKeyValueServiceClient(conn)
			localLatencies := make([]time.Duration, 0, config.OperationsPerClient)

			for j := 0; j < config.OperationsPerClient; j++ {
				atomic.AddInt64(&totalOps, 1)

				isRead := rand.Float64() < config.ReadRatio
				opStart := time.Now()
				var success bool

				if isRead {
					key := fmt.Sprintf("preload-key-%d", rand.Intn(10000))
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					_, err := client.Get(ctx, &pb.GetRequest{Key: key})
					cancel()
					success = err == nil
				} else {
					key := fmt.Sprintf("loadtest-key-%d-%d", clientID, j)
					value := fmt.Sprintf("loadtest-value-%d-%d", clientID, j)
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					resp, err := client.Set(ctx, &pb.SetRequest{Key: key, Value: value})
					cancel()
					success = err == nil && resp != nil && resp.Success
				}

				latency := time.Since(opStart)
				localLatencies = append(localLatencies, latency)

				if success {
					atomic.AddInt64(&successOps, 1)
				} else {
					atomic.AddInt64(&failedOps, 1)
				}
			}

			latencyMu.Lock()
			allLatencies = append(allLatencies, localLatencies...)
			latencyMu.Unlock()
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)

	return LoadTestResult{
		TotalOperations:   totalOps,
		SuccessOperations: successOps,
		FailedOperations:  failedOps,
		TotalDuration:     duration,
		Latencies:         allLatencies,
	}
}

func printResults(result LoadTestResult) {
	fmt.Println()
	fmt.Println("=== Load Test Results ===")
	fmt.Printf("Total operations:  %d\n", result.TotalOperations)
	fmt.Printf("Successful:        %d (%.2f%%)\n", result.SuccessOperations, float64(result.SuccessOperations)/float64(result.TotalOperations)*100)
	fmt.Printf("Failed:            %d (%.2f%%)\n", result.FailedOperations, float64(result.FailedOperations)/float64(result.TotalOperations)*100)
	fmt.Printf("Total duration:    %v\n", result.TotalDuration)
	fmt.Printf("Throughput:        %.2f ops/sec\n", float64(result.TotalOperations)/result.TotalDuration.Seconds())
	fmt.Println()

	// Calculate percentiles
	if len(result.Latencies) > 0 {
		sort.Slice(result.Latencies, func(i, j int) bool {
			return result.Latencies[i] < result.Latencies[j]
		})

		p50idx := len(result.Latencies) * 50 / 100
		p95idx := len(result.Latencies) * 95 / 100
		p99idx := len(result.Latencies) * 99 / 100

		var sum time.Duration
		for _, l := range result.Latencies {
			sum += l
		}
		avg := sum / time.Duration(len(result.Latencies))

		fmt.Println("Latency (ms):")
		fmt.Printf("  Average: %.2f\n", float64(avg.Microseconds())/1000)
		fmt.Printf("  p50:     %.2f\n", float64(result.Latencies[p50idx].Microseconds())/1000)
		fmt.Printf("  p95:     %.2f\n", float64(result.Latencies[p95idx].Microseconds())/1000)
		fmt.Printf("  p99:     %.2f\n", float64(result.Latencies[p99idx].Microseconds())/1000)
		fmt.Printf("  Min:     %.2f\n", float64(result.Latencies[0].Microseconds())/1000)
		fmt.Printf("  Max:     %.2f\n", float64(result.Latencies[len(result.Latencies)-1].Microseconds())/1000)
	}
}
