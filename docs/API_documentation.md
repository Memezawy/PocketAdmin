# PocketAdmin Agent API Documentation

## Overview

The PocketAdmin Agent API provides endpoints for health checking, system metrics collection, and command execution. All endpoints are prefixed with `/api/v1/`.

**Base URL**: `http://localhost:<port>/api/v1`

**Content-Type**: `application/json`

---

## Endpoints

### 1. Health Check

Check if the agent is alive and responding.

**Endpoint**: `GET /api/v1/health`

**Method**: `GET`

**Request Parameters**: None

**Response**:
- **Status Code**: `200 OK`
- **Body**:
```json
{
  "status": "ok",
  "time": "2024-01-01T12:00:00Z"
}
```

**Error Responses**:
- **Status Code**: `405 Method Not Allowed`
- **Body**:
```json
{
  "error": "method not allowed"
}
```

**Example Request**:
```bash
curl -X GET http://localhost:8080/api/v1/health
```

**Example Response**:
```json
{
  "status": "ok",
  "time": "2024-01-15T10:30:45.123Z"
}
```

---

### 2. System Metrics

Retrieve current system statistics including CPU, memory, disk usage, and uptime.

**Endpoint**: `GET /api/v1/metrics`

**Method**: `GET`

**Request Parameters**: None

**Response**:
- **Status Code**: `200 OK`
- **Body**:
```json
{
  "stats": {
    "cpu_usage_percent": 25.5,
    "mem_total_bytes": 8589934592,
    "mem_used_bytes": 4294967296,
    "mem_percent": 50.0,
    "disk_total_bytes": 107374182400,
    "disk_free_bytes": 53687091200,
    "disk_percent": 50.0,
    "uptime_seconds": 86400,
    "timestamp": 1705315845
  }
}
```

**Response Fields**:
- `cpu_usage_percent` (float64): CPU usage percentage since last sample
- `mem_total_bytes` (uint64): Total system memory in bytes
- `mem_used_bytes` (uint64): Memory currently used in bytes
- `mem_percent` (float64): Memory usage percentage
- `disk_total_bytes` (uint64): Total disk size in bytes
- `disk_free_bytes` (uint64): Free disk space in bytes
- `disk_percent` (float64): Disk usage percentage
- `uptime_seconds` (uint64): System uptime in seconds
- `timestamp` (int64): Unix timestamp of when this snapshot was taken

**Error Responses**:
- **Status Code**: `405 Method Not Allowed`
- **Body**:
```json
{
  "error": "method not allowed"
}
```

**Example Request**:
```bash
curl -X GET http://localhost:8080/api/v1/metrics
```

**Example Response**:
```json
{
  "stats": {
    "cpu_usage_percent": 12.34,
    "mem_total_bytes": 17179869184,
    "mem_used_bytes": 8589934592,
    "mem_percent": 50.0,
    "disk_total_bytes": 500107862016,
    "disk_free_bytes": 250053931008,
    "disk_percent": 50.0,
    "uptime_seconds": 172800,
    "timestamp": 1705315845
  }
}
```

**Notes**:
- Metrics are updated every 1 second in the background
- CPU usage is calculated as a percentage since the last sample
- Disk metrics are collected for the root partition (`/`)

---

### 3. Command Execution

A test POST endpoint prints to the console the recieved value

**Endpoint**: `POST /api/v1/command`

**Method**: `POST`

**Query Parameters**:
- None

**Request Body**: 
- Content-Type: `application/json`
- Body: JSON payload (currently logged but not processed)
- Example 
```json
{
	"commands": "Stop"
}
```

**Response**:
- **Status Code**: `200 OK`
- **Body**:
```json
{
  "response": "received command"
}
```

**Error Responses**:
- **Status Code**: `405 Method Not Allowed`
- **Body**:
```json
{
  "error": "method not allowed"
}
```

- **Status Code**: `400 Bad Request`
- **Body**:
```json
{
  "error": "command is required"
}
```

- **Status Code**: `500 Internal Server Error`
- **Body**:
```json
{
  "error": "failed to read body"
}
```

**Example Request**:
```bash
curl -X POST http://localhost:8080/api/v1/command \
  -H "Content-Type: application/json" \
  -d '{"command": "Start"}'
```

**Example Response**:
```json
{
  "response": "received command"
}
```

**Notes**:
- Currently, this endpoint logs the command body but does not execute commands
- Command execution functionality is planned for future implementation

---

## Server Configuration

The API server has the following timeout settings:
- **ReadTimeout**: 10 seconds
- **WriteTimeout**: 10 seconds
- **IdleTimeout**: 30 seconds

---

## Error Handling

All endpoints return JSON error responses with appropriate HTTP status codes:
- `405 Method Not Allowed`: Request method is not supported for the endpoint
- `500 Internal Server Error`: Internal server error occurred
---

## Future Enhancements

The following features are planned but not yet implemented:
- Authentication and authorization middleware
- Command execution logic
- Additional system metrics
- WebSocket support for real-time updates

