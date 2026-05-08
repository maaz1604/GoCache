.PHONY: all build test bench clean proto run-server run-client loadtest

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOGET=$(GOCMD) get

# Binary names
SERVER_BINARY=server
CLIENT_BINARY=client
LOADTEST_BINARY=loadtest

# Build directories
BUILD_DIR=bin

all: proto build

# Generate protobuf files
proto:
	protoc --go_out=. --go-grpc_out=. proto/kvstore.proto

# Build all binaries
build: build-server build-client build-loadtest

build-server:
	$(GOBUILD) -o $(BUILD_DIR)/$(SERVER_BINARY) ./server

build-client:
	$(GOBUILD) -o $(BUILD_DIR)/$(CLIENT_BINARY) ./client

build-loadtest:
	$(GOBUILD) -o $(BUILD_DIR)/$(LOADTEST_BINARY) ./cmd/loadtest

# Run tests
test:
	$(GOTEST) -v -race ./...

# Run benchmarks
bench:
	$(GOTEST) -bench=. -benchmem ./benchmarks
	$(GOTEST) -bench=. -benchmem ./pkg/...

# Run server
run-server:
	$(GOCMD) run ./server

# Run client demo
run-client:
	$(GOCMD) run ./client

# Run load test (default: 100 clients, 1000 ops each)
loadtest:
	$(GOCMD) run ./cmd/loadtest -c 100 -n 1000

# Heavy load test (10K+ concurrent requests)
loadtest-heavy:
	$(GOCMD) run ./cmd/loadtest -c 100 -n 100 -r 0.8

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)

# Install dependencies
deps:
	$(GOGET) google.golang.org/grpc
	$(GOGET) google.golang.org/protobuf/cmd/protoc-gen-go
	$(GOGET) google.golang.org/grpc/cmd/protoc-gen-go-grpc

# Run multiple nodes for testing
run-multi-node:
	@echo "Starting node 1 on port 50051..."
	GOCACHE_NODE_ID=node1 GOCACHE_PORT=50051 $(GOCMD) run ./server &
	@sleep 2
	@echo "Starting node 2 on port 50052..."
	GOCACHE_NODE_ID=node2 GOCACHE_PORT=50052 $(GOCMD) run ./server &
	@sleep 2
	@echo "Starting node 3 on port 50053..."
	GOCACHE_NODE_ID=node3 GOCACHE_PORT=50053 $(GOCMD) run ./server &
	@echo "All nodes started. Use 'make stop-nodes' to stop."

stop-nodes:
	@pkill -f "go-build.*server" || true
	@echo "Nodes stopped."

# Help
help:
	@echo "GoCache Makefile Commands:"
	@echo "  make proto        - Generate protobuf files"
	@echo "  make build        - Build all binaries"
	@echo "  make test         - Run all tests with race detection"
	@echo "  make bench        - Run benchmarks"
	@echo "  make run-server   - Start the cache server"
	@echo "  make run-client   - Run the demo client"
	@echo "  make loadtest     - Run load test (100 clients, 1000 ops)"
	@echo "  make loadtest-heavy - Run heavy load test"
	@echo "  make clean        - Remove build artifacts"
	@echo "  make deps         - Install dependencies"
