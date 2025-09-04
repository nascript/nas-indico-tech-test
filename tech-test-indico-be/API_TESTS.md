# API Testing Guide

Testing guide for Tech Test Recruitment API using HTTP requests. All tests comply with specifications in `be-instruction.md`.

## Prerequisites

1. Ensure application is running at `http://localhost:8080`
2. Database has been migrated and seeded with data
3. Use HTTP client like Postman, Insomnia, or VS Code REST Client

## 1. Health Check

### Test Basic Health
```http
GET http://localhost:8080/health
```

**Expected Response:**
- Status: `200 OK`
- Body: Health status information

## 2. Orders API Tests

### 2.1 Create Order - Success Case
```http
POST http://localhost:8080/api/v1/orders
Content-Type: application/json

{
  "product_id": 127,
  "quantity": 1,
  "buyer_id": "user-123"
}
```

**Expected Response:**
- Status: `201 Created`
- Body: Order object with id, product_id, quantity, buyer_id, status, created_at

### 2.2 Create Order - Invalid Input
```http
POST http://localhost:8080/api/v1/orders
Content-Type: application/json

{
  "product_id": 127,
  "quantity": 0,
  "buyer_id": "user-123"
}
```

**Expected Response:**
- Status: `400 Bad Request`
- Body: Error message for invalid quantity

### 2.3 Create Order - Missing Required Field
```http
POST http://localhost:8080/api/v1/orders
Content-Type: application/json

{
  "product_id": 127,
  "quantity": 1
}
```

**Expected Response:**
- Status: `400 Bad Request`
- Body: Error message for missing buyer_id

### 2.4 Create Order - Non-existent Product
```http
POST http://localhost:8080/api/v1/orders
Content-Type: application/json

{
  "product_id": 99999,
  "quantity": 1,
  "buyer_id": "user-123"
}
```

**Expected Response:**
- Status: `404 Not Found`
- Body: Error message for product not found

### 2.5 Get Order by ID - Success
```http
GET http://localhost:8080/api/v1/orders/1
Content-Type: application/json
```

**Expected Response:**
- Status: `200 OK`
- Body: Order details

### 2.6 Get Order by ID - Not Found
```http
GET http://localhost:8080/api/v1/orders/99999
Content-Type: application/json
```

**Expected Response:**
- Status: `404 Not Found`
- Body: Error message for order not found

### 2.7 Get Product by ID - Success
```http
GET http://localhost:8080/api/v1/orders/products/127
Content-Type: application/json
```

**Expected Response:**
- Status: `200 OK`
- Body: Product details with stock information

### 2.8 Get Product by ID - Not Found
```http
GET http://localhost:8080/api/v1/orders/products/99999
Content-Type: application/json
```

**Expected Response:**
- Status: `404 Not Found`
- Body: Error message for product not found

## 3. Settlement Jobs API Tests

### 3.1 Create Settlement Job - Success
```http
POST http://localhost:8080/api/v1/jobs/settlement
Content-Type: application/json

{
  "from": "2025-01-01",
  "to": "2025-01-31"
}
```

**Expected Response:**
- Status: `201 Created`
- Body: Job object with job_id, status (QUEUED), message

### 3.2 Create Settlement Job - Invalid Date Format
```http
POST http://localhost:8080/api/v1/jobs/settlement
Content-Type: application/json

{
  "from": "01-01-2025",
  "to": "31-01-2025"
}
```

**Expected Response:**
- Status: `400 Bad Request`
- Body: Error message for invalid date format

### 3.3 Create Settlement Job - Invalid Date Range
```http
POST http://localhost:8080/api/v1/jobs/settlement
Content-Type: application/json

{
  "from": "2025-01-31",
  "to": "2025-01-01"
}
```

**Expected Response:**
- Status: `400 Bad Request`
- Body: Error message for invalid date range (to date before from date)

### 3.4 Get Job Status - Success
```http
GET http://localhost:8080/api/v1/jobs/{job_id}
Content-Type: application/json
```

**Expected Response:**
- Status: `200 OK`
- Body: Job details with id, type, status, progress, processed, total, etc.

### 3.5 Get Job Status - Not Found
```http
GET http://localhost:8080/api/v1/jobs/00000000-0000-0000-0000-000000000000
Content-Type: application/json
```

**Expected Response:**
- Status: `404 Not Found`
- Body: Error message for job not found

### 3.6 Cancel Job - Success
```http
POST http://localhost:8080/api/v1/jobs/{job_id}/cancel
Content-Type: application/json
```

**Expected Response:**
- Status: `200 OK`
- Body: Success message for job cancellation

### 3.7 Download Settlement Result - Success
```http
GET http://localhost:8080/api/v1/jobs/{job_id}/download
```

**Expected Response:**
- Status: `200 OK`
- Content-Type: `application/octet-stream`
- Content-Disposition: `attachment; filename=settlement_{job_id}.csv`
- Body: CSV file content

### 3.8 Download Settlement Result - Job Not Completed
```http
GET http://localhost:8080/api/v1/jobs/{running_job_id}/download
```

**Expected Response:**
- Status: `400 Bad Request`
- Body: Error message for job not completed yet

## 4. Stress Testing - Overselling Prevention

### 4.1 Concurrent Orders Test

For this test, use tools that support concurrent requests or automation scripts.

**Test Scenario:**
1. Reset product stock to 100
2. Send 500 concurrent requests for order quantity 1
3. Verify only 100 orders succeed
4. Verify stock becomes 0
5. Verify 400 requests get OUT_OF_STOCK error

**Sample Request (send 500x concurrently):**
```http
POST http://localhost:8080/api/v1/orders
Content-Type: application/json

{
  "product_id": 1,
  "quantity": 1,
  "buyer_id": "stress-test-user-{random_id}"
}
```

**Expected Results:**
- 100 requests: Status `201 Created`
- 400 requests: Status `409 Conflict` with error code `OUT_OF_STOCK`
- Final product stock: 0
- Total orders created: 100

### 4.2 Large Quantity Order Test
```http
POST http://localhost:8080/api/v1/orders
Content-Type: application/json

{
  "product_id": 127,
  "quantity": 999999,
  "buyer_id": "large-order-user"
}
```

**Expected Response:**
- Status: `409 Conflict` (if stock is insufficient)
- Body: Error message OUT_OF_STOCK

## 5. Settlement Job Performance Test

### 5.1 Large Date Range Settlement
```http
POST http://localhost:8080/api/v1/jobs/settlement
Content-Type: application/json

{
  "from": "2025-01-01",
  "to": "2025-12-31"
}
```

**Expected Behavior:**
- Job should process ~1M transactions efficiently
- Memory usage should remain stable
- Progress should update incrementally
- Final CSV should be generated successfully

### 5.2 Monitor Job Progress
```http
GET http://localhost:8080/api/v1/jobs/{job_id}
Content-Type: application/json
```

**Monitor these fields:**
- `status`: QUEUED → RUNNING → COMPLETED
- `processed`: Should increment over time
- `progress_percent`: Should increase from 0 to 100
- `result_path`: Should be populated when completed

## 6. Edge Cases and Error Handling

### 6.1 Invalid JSON Format
```http
POST http://localhost:8080/api/v1/orders
Content-Type: application/json

{
  "product_id": 127,
  "quantity": 1,
  "buyer_id": "user-123"
  // Missing closing brace
```

**Expected Response:**
- Status: `400 Bad Request`
- Body: JSON parsing error

### 6.2 Wrong Content-Type
```http
POST http://localhost:8080/api/v1/orders
Content-Type: text/plain

{"product_id": 127, "quantity": 1, "buyer_id": "user-123"}
```

**Expected Response:**
- Status: `400 Bad Request`
- Body: Content-Type error

### 6.3 Invalid HTTP Method
```http
PUT http://localhost:8080/api/v1/orders
Content-Type: application/json

{"product_id": 127, "quantity": 1, "buyer_id": "user-123"}
```

**Expected Response:**
- Status: `405 Method Not Allowed`

### 6.4 Non-existent Endpoint
```http
GET http://localhost:8080/api/v1/nonexistent
Content-Type: application/json
```

**Expected Response:**
- Status: `404 Not Found`

## 7. Security Tests

### 7.1 SQL Injection Attempt
```http
POST http://localhost:8080/api/v1/orders
Content-Type: application/json

{
  "product_id": "1; DROP TABLE products; --",
  "quantity": 1,
  "buyer_id": "user-123"
}
```

**Expected Response:**
- Status: `400 Bad Request`
- Body: Type validation error (product_id should be integer)
- Database should remain intact

### 7.2 XSS Attempt in buyer_id
```http
POST http://localhost:8080/api/v1/orders
Content-Type: application/json

{
  "product_id": 127,
  "quantity": 1,
  "buyer_id": "<script>alert('xss')</script>"
}
```

**Expected Response:**
- Status: `201 Created` (input should be properly escaped/sanitized)
- buyer_id should be stored safely without executing script

## 8. Performance Benchmarks

### 8.1 Response Time Test

Measure response times for:
- Simple order creation: < 100ms
- Order retrieval: < 50ms
- Product lookup: < 50ms
- Settlement job creation: < 200ms
- Job status check: < 50ms

### 8.2 Throughput Test

Test sustained load:
- 100 concurrent users creating orders
- Monitor response times and error rates
- Ensure no degradation over time

## 9. Idempotency Tests

### 9.1 Settlement Job Idempotency

1. Create settlement job for date range
2. Wait for completion
3. Create another settlement job for same date range
4. Compare results - should be identical

```http
# First job
POST http://localhost:8080/api/v1/jobs/settlement
Content-Type: application/json

{
  "from": "2025-01-01",
  "to": "2025-01-07"
}

# Second job (after first completes)
POST http://localhost:8080/api/v1/jobs/settlement
Content-Type: application/json

{
  "from": "2025-01-01",
  "to": "2025-01-07"
}
```

**Expected Behavior:**
- Both jobs should complete successfully
- Settlement results should be identical
- CSV files should have same content

## 10. Test Automation Scripts

For automated testing, use tools like:
- **Newman** (Postman CLI)
- **Artillery** for load testing
- **k6** for performance testing
- **Custom Go scripts** for concurrent testing

### Sample k6 Script for Overselling Test

```javascript
import http from 'k6/http';
import { check } from 'k6';

export let options = {
  vus: 500, // 500 virtual users
  duration: '10s',
};

export default function() {
  let payload = JSON.stringify({
    product_id: 1,
    quantity: 1,
    buyer_id: `user-${__VU}-${__ITER}`
  });
  
  let params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };
  
  let response = http.post('http://localhost:8080/api/v1/orders', payload, params);
  
  check(response, {
    'status is 201 or 409': (r) => r.status === 201 || r.status === 409,
  });
}
```

## Notes

1. **Database State**: Some tests require database state reset
2. **Concurrent Testing**: Use tools that support concurrent requests
3. **Monitoring**: Monitor memory usage during settlement job processing
4. **Cleanup**: Delete test CSV files after completion
5. **Environment**: Test in isolated environment for consistent results

## Expected Performance Metrics

- **Order Creation**: < 100ms response time
- **Overselling Prevention**: 100% accuracy with 500 concurrent requests
- **Settlement Processing**: ~1M transactions in < 5 minutes
- **Memory Usage**: Stable during processing (no memory leaks)
- **CSV Generation**: Valid file with correct format