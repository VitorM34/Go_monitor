# Service Monitor API Documentation

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

Currently, the API does not require authentication. In production, you should implement proper authentication and authorization.

## Endpoints

### Services

#### Create Service

```http
POST /services
```

**Request Body:**

```json
{
  "name": "Google",
  "type": "http",
  "endpoint": "https://google.com",
  "interval": 30,
  "timeout": 5,
  "expected_status": 200
}
```

**Response:**

```json
{
  "id": 1,
  "name": "Google",
  "type": "http",
  "endpoint": "https://google.com",
  "interval": 30,
  "timeout": 5,
  "expected_status": 200,
  "status": "unknown",
  "last_check": null,
  "enabled": true,
  "created_at": "2024-01-20T10:00:00Z",
  "updated_at": "2024-01-20T10:00:00Z"
}
```

#### Get All Services

```http
GET /services
```

**Response:**

```json
[
  {
    "id": 1,
    "name": "Google",
    "type": "http",
    "endpoint": "https://google.com",
    "interval": 30,
    "timeout": 5,
    "expected_status": 200,
    "status": "up",
    "last_check": "2024-01-20T10:05:00Z",
    "enabled": true,
    "created_at": "2024-01-20T10:00:00Z",
    "updated_at": "2024-01-20T10:05:00Z"
  }
]
```

#### Get Service by ID

```http
GET /services/{id}
```

**Response:**

```json
{
  "id": 1,
  "name": "Google",
  "type": "http",
  "endpoint": "https://google.com",
  "interval": 30,
  "timeout": 5,
  "expected_status": 200,
  "status": "up",
  "last_check": "2024-01-20T10:05:00Z",
  "enabled": true,
  "created_at": "2024-01-20T10:00:00Z",
  "updated_at": "2024-01-20T10:05:00Z"
}
```

#### Update Service

```http
PUT /services/{id}
```

**Request Body:**

```json
{
  "name": "Updated Google",
  "interval": 60,
  "enabled": false
}
```

#### Delete Service

```http
DELETE /services/{id}
```

**Response:** `204 No Content`

### Health Checks

#### Get Health Checks for Service

```http
GET /services/{id}/healthchecks?limit=50
```

**Response:**

```json
[
  {
    "id": 1,
    "service_id": 1,
    "status": "success",
    "latency": 150,
    "error": null,
    "timestamp": "2024-01-20T10:05:00Z"
  }
]
```

#### Get Metrics

```http
GET /metrics
```

**Response:**

```json
[
  {
    "service_id": 1,
    "service_name": "Google",
    "uptime": 99.5,
    "avg_latency": 145.2,
    "total_checks": 100,
    "successful_checks": 99,
    "failed_checks": 1,
    "last_check": "2024-01-20T10:05:00Z"
  }
]
```

### Incidents

#### Get All Incidents

```http
GET /incidents?limit=50
```

**Response:**

```json
[
  {
    "id": 1,
    "service_id": 1,
    "title": "Service 'Google' is experiencing issues",
    "description": "Service check failed with error: connection timeout",
    "severity": "high",
    "status": "open",
    "started_at": "2024-01-20T09:30:00Z",
    "resolved_at": null,
    "created_at": "2024-01-20T09:30:00Z",
    "updated_at": "2024-01-20T09:30:00Z"
  }
]
```

#### Get Incident by ID

```http
GET /incidents/{id}
```

**Response:**

```json
{
  "id": 1,
  "service_id": 1,
  "title": "Service 'Google' is experiencing issues",
  "description": "Service check failed with error: connection timeout",
  "severity": "high",
  "status": "resolved",
  "started_at": "2024-01-20T09:30:00Z",
  "resolved_at": "2024-01-20T09:35:00Z",
  "created_at": "2024-01-20T09:30:00Z",
  "updated_at": "2024-01-20T09:35:00Z"
}
```

### Health Check

#### Application Health

```http
GET /health
```

**Response:**

```json
{
  "status": "healthy",
  "timestamp": "2024-01-20T10:05:00Z"
}
```

## Service Types

### HTTP/HTTPS

- **Type:** `http`
- **Endpoint:** Full URL (e.g., `https://example.com/health`)
- **Expected Status:** HTTP status code (default: 200)

### TCP

- **Type:** `tcp`
- **Endpoint:** Host and port (e.g., `example.com:5432`)
- **Expected Status:** Not used

### gRPC

- **Type:** `grpc`
- **Endpoint:** Host and port (e.g., `example.com:9090`)
- **Expected Status:** Not used

## Status Values

### Service Status

- `up` - Service is responding normally
- `down` - Service is not responding
- `degraded` - Service is responding but slowly
- `unknown` - Service hasn't been checked yet

### Health Check Status

- `success` - Check passed
- `failure` - Check failed
- `timeout` - Check timed out

### Incident Severity

- `low` - Minor issue
- `medium` - Moderate issue
- `high` - Serious issue
- `critical` - Critical issue

### Incident Status

- `open` - Incident is ongoing
- `resolved` - Incident has been resolved

## Error Responses

All error responses follow this format:

```json
{
  "error": "Error message description"
}
```

Common HTTP status codes:

- `400 Bad Request` - Invalid request data
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

## Rate Limiting

Currently, there is no rate limiting implemented. In production, you should implement rate limiting to prevent abuse.

## Examples

### Create an HTTP Service

```bash
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My API",
    "type": "http",
    "endpoint": "https://api.example.com/health",
    "interval": 60,
    "timeout": 10,
    "expected_status": 200
  }'
```

### Create a TCP Service

```bash
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Database",
    "type": "tcp",
    "endpoint": "db.example.com:5432",
    "interval": 120,
    "timeout": 5
  }'
```

### Create a gRPC Service

```bash
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "gRPC Service",
    "type": "grpc",
    "endpoint": "grpc.example.com:9090",
    "interval": 30,
    "timeout": 5
  }'
```

### Get Service Metrics

```bash
curl -s http://localhost:8080/api/v1/metrics | jq .
```

### Monitor Service Health

```bash
# Get all services
curl -s http://localhost:8080/api/v1/services | jq '.[] | {name, status, last_check}'

# Get recent incidents
curl -s http://localhost:8080/api/v1/incidents | jq '.[] | {title, severity, status, started_at}'
```
