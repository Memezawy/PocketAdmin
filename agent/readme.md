This README is designed specifically for the `/agent` directory of your project. It focuses on the technical implementation, deployment, and security of the Go-based backend.

---

# 🚀 PocketAdmin Agent

The **PocketAdmin Agent** is a lightweight, high-performance monitoring and control server written in Go. It acts as the secure bridge between your host system and the PocketAdmin Mobile Client.

## 🛠️ Tech Stack & Design

* **Language:** Go (Golang) 1.22+
* **Architecture:** Modular Internal Package Pattern.
* **Security:** Asymmetric Cryptography (Ed25519) with Replay Protection. *(Planned)*
* **Communication:** REST API + WebSockets for streaming logs. *(Planned)*

---

## 📋 Implementation Status

### Implemented ✅
- **System Metrics Collection** (`internal/system/collector.go`)
  - CPU usage percentage (via `/proc/stat`)
  - Memory usage (total, used, percentage via `/proc/meminfo`)
  - Disk usage (total, free, percentage via `syscall.Statfs`)
  - System uptime (via `/proc/uptime`)
  - Thread-safe background collection with configurable update interval
- **Utility Functions** (`internal/utils/converstion.go`)
  - `BytesToMB()` - Convert bytes to megabytes
  - `BytesToGB()` - Convert bytes to gigabytes
  - `SecondsToMinutes()` - Convert seconds to minutes and seconds
- **HTTP API Server** (`internal/api/`)
  - REST API endpoints with JSON responses
  - Health check endpoint (`GET /api/v1/health`)
  - Metrics endpoint (`GET /api/v1/metrics`)
  - Command endpoint (`POST /api/v1/command`)
  - Graceful server shutdown support
  - Configurable timeouts (read, write, idle)
- **Main Entry Point** (`cmd/agent/main.go`)
  - Collector initialization and background updates
  - Real-time stats display in console

### In Progress / Planned 🚧
- WebSocket support for log streaming
- Cryptographic signature verification (`internal/auth/`)
- Docker container management
- Log tailing and indexing (`internal/logs/`)
- Alert system with long polling (`internal/notify/`)
- Configuration file support

---

## 📂 Project Structure

The agent follows the standard Go project layout to ensure modularity and complete isolation of concerns:

```text
agent/
├── cmd/agent/          # Entry point (main.go) ✅
├── internal/
│   ├── api/            # HTTP Handlers & Middleware ✅
│   ├── auth/           # Cryptographic Signature Verification 🚧
│   ├── system/         # Metric collection (CPU, RAM, Disk, Uptime) ✅
│   ├── utils/          # Utility functions (conversions) ✅
│   ├── logs/           # Log tailing and byte-offset indexing 🚧
│   └── notify/         # Long Polling and Alert logic 🚧
├── configs/            # Configuration templates 🚧
├── go.mod              # Go module definition ✅
└── scripts/            # Build and install scripts 🚧

Legend: ✅ Implemented | 🚧 Planned/In Progress
```

---

## 🔐 Security Model: Dual-Key Signature (Planned)

The Agent will not use passwords. Instead, it will verify every request using cryptographic signatures.

### Planned Verification Logic

For every request, the Agent will expect a signature header. The signature will be verified using the following formula:

* **Telemetry Key:** Authorized for `GET` requests (Stats, Logs).
* **Admin Key:** Authorized for `POST/PUT/DELETE` requests (Container Restart, System Commands).

**Status:** Security implementation is planned for the next development phase.

---

## 🚀 Getting Started

### 1. Prerequisites

* Linux Host (Kernel 4.x+)
* Go 1.22+ (for building from source)
* Docker installed (required for future Docker management features)

### 2. Build & Run

The agent runs as a console application that displays system metrics and serves an HTTP API:

```bash
# Build the static binary
go build -o pocket-admin-agent ./cmd/agent/main.go

# Run the agent (displays real-time stats in console and starts API server)
./pocket-admin-agent
```

**Current Output:**
The agent will:
- Start an HTTP API server (default port: `8080`)
- Continuously display system metrics in the console:
  - Timestamp
  - CPU Usage percentage
  - Memory usage (used/total in MB with percentage)
  - Disk usage (free/total in GB with percentage)
  - System uptime (minutes and seconds)

**API Access:**
- Health check: `GET http://localhost:8080/api/v1/health`
- System metrics: `GET http://localhost:8080/api/v1/metrics`
- Command execution (dummy): `POST http://localhost:8080/api/v1/command`

Press `Ctrl+C` to stop.

### 3. Configuration (Planned)

Configuration file support is planned. Future configuration will include:

```bash
cp configs/config.example.yml configs/config.yml
```

**Planned Environment Variables:**

* `AGENT_PORT`: Port to listen on (Default: `8080`)
* `AGENT_LOG_LEVEL`: `info`, `debug`, or `error`

---

## 📡 API Endpoints

The following REST API endpoints are available:

| Endpoint | Method | Role | Description | Status |
| --- | --- | --- | --- | --- |
| `/api/v1/health` | `GET` | Telemetry | Returns agent health status and current time. | ✅ Implemented |
| `/api/v1/metrics` | `GET` | Telemetry | Returns CPU, RAM, Disk usage, and system uptime. | ✅ Implemented |
| `/api/v1/command` | `POST` | Admin | Receives commands for execution (currently logs and acknowledges). | 🚧 Planned |
| `/api/v1/logs/stream` | `WS` | Telemetry | WebSocket for real-time log tailing. | 🚧 Planned |
| `/api/v1/docker/list` | `GET` | Telemetry | Lists all running containers. | 🚧 Planned |
| `/api/v1/docker/ctrl` | `POST` | Admin | Start, Stop, or Restart a container. | 🚧 Planned |
| `/api/v1/alerts/poll` | `GET` | Telemetry | Long Polling endpoint for real-time alerts. | 🚧 Planned |

**API Documentation:** See `API_documentation.md` for detailed endpoint documentation, request/response formats, and examples.

**Note:** All endpoints return JSON responses. The API server includes configurable timeouts (10s read, 10s write, 30s idle) for protection.

---

## 🛠️ Development

### Adding a New Metric

To add a new system metric, modify `internal/system/collector.go`. The `Stats` struct contains all collected metrics, and the `updateStats()` method is where new metric collection logic should be added. Ensure the logic is isolated from the API handlers to maintain testability.

**Example:** The current implementation collects:
- CPU usage via `/proc/stat`
- Memory usage via `/proc/meminfo`
- Disk usage via `syscall.Statfs`
- System uptime via `/proc/uptime`

### Using the Collector

The `system.Collector` is thread-safe and designed for concurrent access:

```go
collector := system.NewCollector()
collector.Start() // Begins background updates

// Get latest stats (safe to call from any goroutine)
stats := collector.GetStats()
fmt.Printf("CPU: %.2f%%\n", stats.CPUUsagePercent)
```

### Next Steps

1. **Authentication** - Add cryptographic signature verification (`internal/auth/verifier.go`)
2. **Command Execution** - Implement actual command execution logic for the `/api/v1/command` endpoint
3. **Docker Integration** - Add container management capabilities
4. **Log Streaming** - Implement WebSocket-based log tailing
5. **Configuration** - Add YAML configuration file support

### Signature Verification (Planned)

The core security logic will reside in `internal/auth/verifier.go`. Any changes to the handshake or signing protocol should be reflected in the Mobile Client's crypto bridge.
