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
- **Main Entry Point** (`cmd/agent/main.go`)
  - Collector initialization and background updates
  - Real-time stats display in console

### In Progress / Planned 🚧
- HTTP API server and REST endpoints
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
│   ├── api/            # HTTP Handlers & Middleware 🚧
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

Currently, the agent runs as a console application that displays system metrics:

```bash
# Build the static binary
go build -o pocket-admin-agent ./cmd/agent/main.go

# Run the agent (displays real-time stats in console)
./pocket-admin-agent
```

**Current Output:**
The agent will continuously display:
- Timestamp
- CPU Usage percentage
- Memory usage (used/total in MB with percentage)
- Disk usage (free/total in GB with percentage)
- System uptime (minutes and seconds)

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

## 📡 API Endpoints (Planned)

The following REST API endpoints are planned for future implementation:

| Endpoint | Method | Role | Description | Status |
| --- | --- | --- | --- | --- |
| `/api/v1/stats` | `GET` | Telemetry | Returns CPU, RAM, and Disk usage. | 🚧 Planned |
| `/api/v1/logs/stream` | `WS` | Telemetry | WebSocket for real-time log tailing. | 🚧 Planned |
| `/api/v1/docker/list` | `GET` | Telemetry | Lists all running containers. | 🚧 Planned |
| `/api/v1/docker/ctrl` | `POST` | Admin | Start, Stop, or Restart a container. | 🚧 Planned |
| `/api/v1/alerts/poll` | `GET` | Telemetry | Long Polling endpoint for real-time alerts. | 🚧 Planned |

**Note:** Currently, system metrics are available via the `system.Collector` struct and can be accessed programmatically. The HTTP API layer is the next development milestone.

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

1. **HTTP Server** - Implement REST API endpoints using the existing `system.Collector`
2. **Authentication** - Add cryptographic signature verification (`internal/auth/verifier.go`)
3. **Docker Integration** - Add container management capabilities
4. **Log Streaming** - Implement WebSocket-based log tailing
5. **Configuration** - Add YAML configuration file support

### Signature Verification (Planned)

The core security logic will reside in `internal/auth/verifier.go`. Any changes to the handshake or signing protocol should be reflected in the Mobile Client's crypto bridge.
