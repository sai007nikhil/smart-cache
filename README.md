# SmartCache

A high-performance, in-memory caching system written in Go with hybrid LRU+LFU eviction policies, TTL support, and optional disk persistence.

## Features

- **Hybrid Eviction Strategy**: Combines LRU (Least Recently Used) and LFU (Least Frequently Used) algorithms with configurable weights
- **TTL Support**: Automatic expiration of cache entries with background garbage collection
- **Disk Persistence**: Optional persistence using BoltDB or BadgerDB with Write-Ahead Logging (WAL)
- **RESTful API**: HTTP endpoints for cache operations
- **High Concurrency**: Thread-safe operations with fine-grained locking
- **Configurable**: YAML/JSON configuration with environment variable overrides
- **Production Ready**: Docker and Kubernetes deployment configurations included

## Quick Start

### Running Locally

```bash
# Build the application
go build -o smartcache

# Run with default configuration
./smartcache

# Run with custom configuration
./smartcache -config config.yaml
```

### Using Docker

```bash
# Build the Docker image
docker build -t smartcache .

# Run with Docker Compose
docker-compose up -d
```

### Kubernetes Deployment

```bash
# Apply all Kubernetes configurations
kubectl apply -f k8s/
```

## API Endpoints

### Set a Value
```bash
curl -X POST http://localhost:8080/api/v1/cache \
  -H "Content-Type: application/json" \
  -d '{"key":"user:123","value":{"name":"John"},"ttl":"5m"}'
```

### Get a Value
```bash
curl http://localhost:8080/api/v1/cache/user:123
```

### Delete a Value
```bash
curl -X DELETE http://localhost:8080/api/v1/cache/user:123
```

### Get Statistics
```bash
curl http://localhost:8080/api/v1/stats
```

### Clear Cache
```bash
curl -X DELETE "http://localhost:8080/api/v1/cache?confirm=true"
```

## Configuration

SmartCache can be configured via YAML file or environment variables:

```yaml
server:
  mode: http          # Server mode: http or grpc
  port: 8080         # HTTP port

cache:
  max_size: 104857600     # Maximum cache size in bytes (100MB)
  default_ttl: 0          # Default TTL (0 = no expiration)
  gc_interval: 60s        # Garbage collection interval

eviction:
  policy: hybrid          # Eviction policy: lru, lfu, or hybrid
  hybrid_alpha: 0.5       # Weight for recency (LRU)
  hybrid_beta: 0.5        # Weight for frequency (LFU)

persistence:
  enabled: true           # Enable disk persistence
  backend: bolt           # Backend: bolt or badger
  path: ./data           # Data directory
  snapshot_interval: 5m   # Snapshot interval
  wal_enabled: true      # Enable Write-Ahead Logging
```

## Environment Variables

- `CACHE_MAX_SIZE`: Maximum cache size in bytes
- `CACHE_DEFAULT_TTL`: Default TTL for entries
- `EVICTION_POLICY`: Eviction policy (lru/lfu/hybrid)
- `PERSISTENCE_ENABLED`: Enable persistence (true/false)
- `PERSISTENCE_BACKEND`: Persistence backend (bolt/badger)
- `LOG_LEVEL`: Logging level (debug/info/warn/error)

## Architecture

SmartCache uses a modular architecture:

- **Cache Core**: Thread-safe in-memory key-value store
- **Eviction Engine**: Pluggable eviction strategies (LRU, LFU, Hybrid)
- **Persistence Layer**: Optional disk persistence with WAL support
- **API Layer**: RESTful HTTP endpoints
- **Configuration**: Flexible configuration management

## Performance

SmartCache is designed for high throughput:

- Target: 100K+ operations per second
- Concurrent access with fine-grained locking
- Efficient memory management
- Benchmark tests included

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run benchmarks
go test -bench=. ./...

# Run specific test
go test -run TestCacheBasicOperations ./cache
```

## Development

```bash
# Format code
go fmt ./...

# Download dependencies
go mod download

# Update dependencies
go mod tidy

# Run linter (requires golangci-lint)
golangci-lint run
```

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.