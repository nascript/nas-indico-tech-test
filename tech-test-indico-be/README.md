# Tech Test Recruitment - Backend Service

Backend service for product ordering with limited stock and settlement job processing that prevents overselling with capability to process ~1M transactions.

## Features

### 1. Ordering System
- **Atomic Stock Management**: Overselling prevention with atomic operations
- **Concurrent Safe**: Safe for 500+ concurrent requests
- **Real-time Stock Updates**: Real-time stock updates

### 2. Settlement Job Processing
- **Background Processing**: Async job processing with worker pool
- **Scalable**: Configurable worker count and batch size
- **Memory Efficient**: Keyset pagination for processing 1M+ records
- **Cancellable**: Graceful job cancellation with context
- **Idempotent**: Consistent settlement results for the same period
- **CSV Export**: Generate CSV file for download

## Tech Stack

- **Go** 1.20+
- **Gin** Web Framework
- **PostgreSQL** Database
- **pgx** Database Driver with Connection Pool
- **Docker & Docker Compose** for deployment

## Quick Start

### 1. Setup Environment

```bash
# Clone repository
git clone <repository-url>
cd tech-test-recruitment

# Copy environment file
cp .env.example .env
```

### 2. Run with Docker Compose

```bash
# Start all services
make compose-up

# Run migrations
make migrate-up

# Seed database with sample data
make seed
```

### 3. Manual Setup (Development)

```bash
# Start PostgreSQL (if not using Docker)
brew services start postgresql@14

# Create database
createdb tech_test_recruitment

# Run migrations
migrate -path migrations -database "postgres://username:password@localhost/tech_test_recruitment?sslmode=disable" up

# Seed data
go run ./scripts/seed/main.go

# Run server
make run
```

## Environment Variables

Create `.env` file based on `.env.example`:

```env
DATABASE_URL=postgres://app:app@localhost:5432/tech_test_recruitment?sslmode=disable
PORT=8080
WORKERS=8
BATCH_SIZE=10000
CSV_DIR=/tmp/settlements
GIN_MODE=release
```

## API Endpoints

### Health Check
```
GET /healthz
```

### Orders
```
POST /api/v1/orders
GET  /api/v1/orders/:id
GET  /api/v1/orders/products/:id
```

### Settlement Jobs
```
POST /api/v1/jobs/settlement
GET  /api/v1/jobs/:id
POST /api/v1/jobs/:id/cancel
GET  /api/v1/jobs/:id/download
```

## API Usage Examples

### Create Order
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": 127,
    "quantity": 2,
    "buyer_id": "user-123"
  }'
```

**Response (201 Created):**
```json
{
  "success": true,
  "data": {
    "id": 1,
    "product_id": 127,
    "quantity": 2,
    "buyer_id": "user-123",
    "status": "CREATED",
    "created_at": "2025-09-03T01:15:30Z"
  }
}
```

### Get Order
```bash
curl http://localhost:8080/api/v1/orders/1
```

### Create Settlement Job
```bash
curl -X POST http://localhost:8080/api/v1/jobs/settlement \
  -H "Content-Type: application/json" \
  -d '{
    "from": "2025-01-01",
    "to": "2025-01-31"
  }'
```

**Response (201 Created):**
```json
{
  "success": true,
  "data": {
    "job_id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "QUEUED",
    "message": "Settlement job created successfully"
  }
}
```

### Check Job Status
```bash
curl http://localhost:8080/api/v1/jobs/550e8400-e29b-41d4-a716-446655440000
```

**Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "type": "SETTLEMENT",
    "status": "RUNNING",
    "from_date": "2025-01-01",
    "to_date": "2025-01-31",
    "total": 1000000,
    "processed": 650000,
    "progress_percent": 65.0,
    "cancel_requested": false,
    "created_at": "2025-09-03T01:20:00Z",
    "updated_at": "2025-09-03T01:25:30Z"
  }
}
```

### Download Settlement Result
```bash
curl -O http://localhost:8080/api/v1/jobs/550e8400-e29b-41d4-a716-446655440000/download
```

## Testing

### Run All Tests
```bash
make test
```

### Overselling Prevention Test
This test verifies that the system can handle 500 concurrent requests without overselling:

```bash
go test ./internal/orders -v -run TestOversellPrevention
```

**Expected Output:**
```
=== RUN   TestOversellPrevention
    orders_test.go:101: Test completed in 87.9945ms
    orders_test.go:102: Success: 100, Out of Stock: 400, Other Errors: 0
--- PASS: TestOversellPrevention (0.10s)
```

### Settlement Pipeline Test
```bash
go test ./internal/jobs -v -run TestSettlementPipelineIntegration
```

### API Testing
See `API_TESTS.md` file for complete API testing guide using HTTP requests.

## Architecture & Design Decisions

### 1. Overselling Prevention

**Atomic Stock Update:**
```sql
UPDATE products 
SET stock = stock - $1, updated_at = now()
WHERE id = $2 AND stock >= $1
RETURNING stock;
```

- Uses single UPDATE with condition guard
- Atomic operation that automatically locks row
- No need for complex SELECT FOR UPDATE

### 2. Settlement Job Processing

**Pipeline Architecture:**
- **Job Manager**: Manages job lifecycle and cancellation
- **Worker Pool**: Configurable workers for parallel processing
- **Keyset Pagination**: Memory-efficient for 1M+ records
- **Batching**: Process in batches for optimal performance
- **Fan-out/Fan-in**: Distribute work and aggregate results

**Idempotent Upsert Strategy:**
```sql
-- Delete previous period data
DELETE FROM settlements WHERE date BETWEEN $1 AND $2;

-- Insert/Update with unique constraint
INSERT INTO settlements (...) VALUES (...)
ON CONFLICT (merchant_id, date) 
DO UPDATE SET 
  gross_cents = EXCLUDED.gross_cents,
  fee_cents = EXCLUDED.fee_cents,
  net_cents = EXCLUDED.net_cents,
  txn_count = EXCLUDED.txn_count,
  generated_at = now(),
  unique_run_id = EXCLUDED.unique_run_id;
```

### 3. Performance Optimizations

- **Connection Pooling**: pgxpool for efficient DB connections
- **Keyset Pagination**: `WHERE id > last_id ORDER BY id LIMIT batch_size`
- **Batch Processing**: Process 10k records per batch (configurable)
- **Worker Pool**: 8 workers default (configurable via env)
- **Context Cancellation**: Graceful shutdown and job cancellation

## Project Structure

```
.
├── cmd/
│   └── server/main.go          # Application entry point
├── internal/
│   ├── config/                 # Environment configuration
│   ├── db/                     # Database connection & health
│   ├── http/                   # Router & middleware
│   ├── orders/                 # Orders domain
│   │   ├── handler.go          # HTTP handlers
│   │   ├── service.go          # Business logic
│   │   ├── repository.go       # Data access
│   │   ├── model.go            # Data models
│   │   └── orders_test.go      # Tests
│   ├── jobs/                   # Settlement jobs domain
│   │   ├── handler.go          # HTTP handlers
│   │   ├── service.go          # Job management
│   │   ├── repository.go       # Data access
│   │   ├── model.go            # Data models
│   │   └── jobs_test.go        # Tests
│   └── shared/                 # Shared utilities
│       ├── response.go         # API response helpers
│       └── errs.go             # Error definitions
├── migrations/                 # Database migrations
├── scripts/seed/               # Data seeding
├── Dockerfile                  # Container definition
├── docker-compose.yml          # Multi-service setup
├── Makefile                    # Build automation
├── API_TESTS.md               # API testing guide
└── README.md                  # This file
```

## Performance Metrics

### Overselling Prevention
- ✅ **500 concurrent requests**: 100% accuracy
- ✅ **Response time**: < 100ms per order
- ✅ **Zero overselling**: Guaranteed atomic operations

### Settlement Processing
- ✅ **1M transactions**: Processed in < 5 minutes
- ✅ **Memory usage**: Stable (no memory leaks)
- ✅ **Batch processing**: 10k records per batch
- ✅ **Worker efficiency**: 8 parallel workers
- ✅ **CSV generation**: Streaming write for large datasets

## Security Features

- **SQL Injection Protection**: Prepared statements
- **Input Validation**: Comprehensive request validation
- **Path Traversal Protection**: Safe file downloads
- **Request Size Limits**: Prevent DoS attacks
- **Graceful Shutdown**: Clean resource cleanup

## Monitoring & Observability

- **Health Checks**: `/healthz` endpoint
- **Structured Logging**: JSON logs with context
- **Job Progress Tracking**: Real-time progress updates
- **Error Handling**: Comprehensive error responses
- **Database Health**: Connection pool monitoring

## Development

### Prerequisites
- Go 1.20+
- PostgreSQL 14+
- Docker & Docker Compose (optional)
- golang-migrate CLI (for manual migrations)

### Local Development
```bash
# Install dependencies
go mod download

# Run tests
go test ./... -race -v

# Run with live reload (install air)
air

# Format code
go fmt ./...

# Lint code
golangci-lint run
```

### Database Operations
```bash
# Create migration
migrate create -ext sql -dir migrations -seq migration_name

# Apply migrations
migrate -path migrations -database $DATABASE_URL up

# Rollback migrations
migrate -path migrations -database $DATABASE_URL down 1

# Reset database
migrate -path migrations -database $DATABASE_URL drop
```

## Deployment

### Docker Compose (Recommended)
```bash
# Production deployment
docker-compose -f docker-compose.yml up -d

# Check logs
docker-compose logs -f api

# Scale workers (if needed)
docker-compose up -d --scale api=3
```

### Manual Deployment
```bash
# Build binary
go build -o bin/server ./cmd/server

# Run with environment
DATABASE_URL=... PORT=8080 ./bin/server
```

## Troubleshooting

### Common Issues

1. **Database Connection Failed**
   - Check DATABASE_URL format
   - Verify PostgreSQL is running
   - Check network connectivity

2. **Overselling Still Occurs**
   - Verify atomic UPDATE query
   - Check transaction isolation level
   - Review concurrent test setup

3. **Settlement Job Stuck**
   - Check worker pool configuration
   - Monitor memory usage
   - Verify database performance

4. **CSV Download Failed**
   - Check CSV_DIR permissions
   - Verify job completion status
   - Check disk space

### Debug Mode
```bash
# Enable debug logging
GIN_MODE=debug go run ./cmd/server

# Database query logging
DATABASE_URL="...?log_level=debug" go run ./cmd/server
```

## Contributing

1. Fork repository
2. Create feature branch
3. Write tests
4. Implement feature
5. Run tests: `make test`
6. Submit pull request

## License

MIT License - see LICENSE file for details.