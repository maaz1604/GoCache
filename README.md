# GoCache

GoCache is a distributed in-memory key-value store built with Go and gRPC. It supports basic CRUD operations, TTL expiration, bulk streaming APIs, and horizontal scaling through consistent hashing.

## Features

- In-memory key-value storage with fast reads and writes
- Optional TTL per key with periodic cleanup
- gRPC API for `Set`, `Get`, `Delete`
- Streaming APIs for `BulkSet` and `BulkGet`
- Consistent hashing for key distribution across nodes
- Cluster node management (`AddNode`, `RemoveNode`, `GetClusterInfo`)
- Load-testing utility for throughput and latency measurement
- Unit tests and benchmark suites

## Project Structure

```text
GoCache/
├── go.mod
├── Makefile
├── README.md
├── benchmarks/
│   └── bench_test.go
├── client/
│   └── client.go
├── cmd/
│   └── loadtest/
│       └── loadtest.go
├── pkg/
│   ├── cluster/
│   │   ├── cluster.go
│   │   ├── nodepool.go
│   │   └── cluster_test.go
│   ├── config/
│   │   └── config.go
│   ├── metrics/
│   │   └── metrics.go
│   └── store/
│       ├── store.go
│       └── store_test.go
├── proto/
│   ├── kvstore.proto
│   ├── kvstore.pb.go
│   └── kvstore_grpc.pb.go
└── server/
    └── server.go
```

## Prerequisites

- Go 1.23+ (module uses Go 1.23.2)
- `protoc` (only needed if you regenerate protobuf stubs)
- `make` (optional, but recommended)

## Setup

1. Clone the repository and open it:

```bash
git clone <your-repo-url>
cd GoCache
```

2. Download dependencies:

```bash
go mod tidy
```

3. (Optional) Regenerate protobuf files:

```bash
make proto
```

## Quick Start

### Start server

```bash
go run ./server
```

Expected log (similar):

```text
GoCache server starting on :50051 (Node: node1, Replicas: 150)
```

### Run demo client (new terminal)

```bash
go run ./client
```

The demo client exercises:

- Set/Get/Delete
- TTL key insertion
- Cluster info
- Add node
- BulkSet/BulkGet streaming

### Run load test

```bash
go run ./cmd/loadtest -c 100 -n 1000 -r 0.8
```

Flags:

- `-addr`: server address (default `localhost:50051`)
- `-c`: concurrent clients (default `100`)
- `-n`: operations per client (default `1000`)
- `-r`: read ratio from `0.0` to `1.0` (default `0.8`)

## Configuration

The server reads environment variables from `pkg/config/config.go`.

- `GOCACHE_NODE_ID`: logical node ID (default `node1`)
- `GOCACHE_PORT`: gRPC port (default `50051`)
- `GOCACHE_REPLICAS`: consistent-hash virtual nodes (default `150`)
- `GOCACHE_TTL_CLEANUP_INTERVAL`: cleanup interval (default `30s`)
- `GOCACHE_CONNECTION_TIMEOUT`: inter-node dial timeout (default `5s`)

Example:

```bash
GOCACHE_NODE_ID=node2 GOCACHE_PORT=50052 go run ./server
```

PowerShell equivalent:

```powershell
$env:GOCACHE_NODE_ID="node2"
$env:GOCACHE_PORT="50052"
go run ./server
```

## Makefile Commands

```bash
make help
```

Common targets:

- `make proto` - generate gRPC/protobuf stubs
- `make build` - build server, client, and loadtest binaries to `bin/`
- `make run-server` - run server
- `make run-client` - run demo client
- `make loadtest` - standard load test
- `make loadtest-heavy` - heavier load profile
- `make test` - run all tests with race detection
- `make bench` - run benchmark suites
- `make clean` - remove build artifacts

## Testing and Benchmarks

Run tests:

```bash
go test -v -race ./...
```

Run benchmarks:

```bash
go test -bench=. -benchmem ./benchmarks
go test -bench=. -benchmem ./pkg/...
```

## gRPC API Summary

Defined in `proto/kvstore.proto`:

- Unary operations:
  - `Set(SetRequest) -> SetResponse`
  - `Get(GetRequest) -> GetResponse`
  - `Delete(DeleteRequest) -> DeleteResponse`
- Streaming operations:
  - `BulkSet(stream SetRequest) -> BulkSetResponse`
  - `BulkGet(stream GetRequest) -> stream GetResponse`
- Cluster operations:
  - `AddNode(NodeRequest) -> NodeResponse`
  - `RemoveNode(NodeRequest) -> NodeResponse`
  - `GetClusterInfo(ClusterInfoRequest) -> ClusterInfoResponse`


## Troubleshooting

- Port in use: change `GOCACHE_PORT`.
- Client cannot connect: verify server is running and `-addr` is correct.
- Protobuf generation fails: ensure `protoc`, `protoc-gen-go`, and `protoc-gen-go-grpc` are installed and on `PATH`.