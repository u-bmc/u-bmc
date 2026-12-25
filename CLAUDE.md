# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

u-bmc is a modern, service-oriented Baseboard Management Controller (BMC) written in Go. It emphasizes reliability, clear separation of concerns, and production-grade APIs through ConnectRPC with REST transcoding.

**Core Technologies:**
- Communication: Embedded NATS for inter-service IPC
- APIs: ConnectRPC with HTTP/1.1, HTTP/2, and HTTP/3 support
- Protocols: JSON and protobuf serialization
- Hardware: GPIO, I2C/SMBus/PMBus, HWMON abstractions
- State: Lightweight state machines with supervision

**Project Status:** Alpha (v1alpha1 schema)

## Build Commands

### Building the Project

```bash
# Build all targets
go build ./...

# Build a specific target (e.g., mock mainboard)
go build -o ubmc-mock ./targets/mainboards/mock

# Build with optimizations for embedded systems
go build -ldflags="-s -w" ./targets/mainboards/mock
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests for a specific package
go test ./pkg/state
go test ./service/powermgr

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run a single test
go test -run TestSpecificTestName ./pkg/state
```

### Code Generation

```bash
# Generate protobuf code (requires buf CLI)
buf generate

# The protobuf schema is in schema/v1alpha1/*.proto
# Generated Go code goes to api/gen/schema/v1alpha1/
```

### Linting and Formatting

```bash
# Format code
go fmt ./...

# Run linters (if golangci-lint is installed)
golangci-lint run

# Run go vet
go vet ./...
```

### Running the Mock Target

```bash
# Run the mock BMC for local testing
sudo go run ./targets/mainboards/mock

# Or build and run
go build -o ubmc-mock ./targets/mainboards/mock
sudo ./ubmc-mock

# Mock target runs on port 443 (HTTPS) - requires root
# Access at: https://localhost:443/
```

## Architecture

### Service-Oriented Design

u-bmc follows a microservices architecture where services communicate over embedded NATS:

1. **Operator** (`service/operator`) - Orchestrates service lifecycle and supervision
2. **IPC** (`service/ipc`) - Embedded NATS server for inter-process communication
3. **Web Server** (`service/websrv`) - HTTPS entrypoint serving ConnectRPC and REST
4. **State Manager** (`service/statemgr`) - System state machines and transitions
5. **Power Manager** (`service/powermgr`) - Host/chassis/BMC power sequencing
6. **Thermal Manager** (`service/thermalmgr`) - Fan control and thermal protection
7. **Sensor Monitor** (`service/sensormon`) - Sensor discovery and sampling
8. **LED Manager** (`service/ledmgr`) - Power/status/identify LED control
9. **Inventory Manager** (`service/inventorymgr`) - Asset and component metadata
10. **User Manager** (`service/usermgr`) - User accounts and authentication
11. **Security Manager** (`service/securitymgr`) - Authorization and security policy
12. **Update Manager** (`service/updatemgr`) - Software/firmware updates
13. **Telemetry** (`service/telemetry`) - Metrics and tracing integration
14. **IPMI Server** (`service/ipmisrv`) - IPMI compatibility layer (in progress)
15. **KVM Server** (`service/kvmsrv`) - Remote video + HID (planned)
16. **Console Server** (`service/consolesrv`) - Serial-over-LAN (planned)

### Service Startup Order

The operator starts services in this order:
1. IPC service (communication infrastructure)
2. Core services in parallel (power, sensors, thermal, state)
3. Management services (inventory, users, security, updates)
4. Protocol services (IPMI, KVM, console)
5. Web server (depends on all other services)

Shutdown proceeds in reverse order while preserving dependencies.

### Package Organization

- `service/` - All BMC services with supervision and lifecycle management
- `pkg/` - Reusable packages (gpio, i2c, state, ipc, telemetry, etc.)
- `schema/v1alpha1/` - Protobuf API definitions (authoritative source)
- `api/gen/schema/v1alpha1/` - Generated Go code from protobuf schemas
- `targets/` - Hardware platform-specific implementations
- `docs/` - Project-wide documentation

### Key Patterns

**Service Interface:**
All services implement `service.Service` interface:
```go
type Service interface {
    Name() string
    Run(ctx context.Context, ipcConn nats.InProcessConnProvider) error
}
```

**IPC Communication:**
Services communicate via NATS request/reply and pub/sub:
```go
// Request/reply for synchronous operations
resp, err := nc.Request("powermgr.power.control", data, timeout)

// Publish for fire-and-forget notifications
nc.Publish("statemgr.event.state_change", data)
```

**State Machines:**
State management uses the `pkg/state` wrapper around qmuntal/stateless:
- Simplified configuration via functional options
- Asynchronous callbacks for persistence and broadcast
- Built-in builders for common BMC patterns (power, thermal, health, firmware)

**Configuration Options:**
Services use functional options pattern:
```go
op := operator.New(
    operator.WithName("production-bmc"),
    operator.WithTimeout(30*time.Second),
    operator.WithWebsrv(websrv.WithPort(8443)),
)
```

## Schema and API

### Protobuf Schema Organization

The API is defined in `schema/v1alpha1/*.proto` files:

- `asset.proto` - Hardware asset information
- `chassis.proto` - Chassis resources and operations
- `host.proto` - Host resources and operations
- `sensor.proto` - Sensor data and monitoring (separated from thermal)
- `thermal.proto` - Thermal management and control
- `led.proto` - LED control operations
- `user.proto` - User management
- `system.proto` - System-wide operations
- `managementcontroller.proto` - BMC management

**Important Schema Separation:**
- `sensor.proto` contains sensor data, readings, and alerts (sensing/measurement)
- `thermal.proto` contains thermal zones, cooling devices, and PID control (management/control)
- Services can import both schemas but should maintain this separation of concerns

### API Access

**ConnectRPC (Primary):**
```go
client := systemv1alpha1connect.NewSystemServiceClient(
    http.DefaultClient,
    "https://bmc.example.com:8443",
)
resp, err := client.GetSystemStatus(ctx, connect.NewRequest(&req))
```

**REST (Transcoded):**
```bash
# Base path: /api/v1alpha1/...
curl -X GET https://bmc.example.com:8443/api/v1alpha1/system/status
curl -X POST https://bmc.example.com:8443/api/v1alpha1/hosts/host.0/power \
  -d '{"action": "HOST_POWER_ACTION_ON"}'
```

## Hardware Integration

### Target Implementation

Each hardware platform lives under `targets/mainboards/<vendor>/<model>/`:
- Implement `main.go` that configures and runs the operator
- Provide platform-specific GPIO/I2C/sensor configuration
- See `targets/mainboards/mock/` for a complete example

### Hardware Abstractions

- **GPIO:** `pkg/gpio` - GPIO control via gpio-cdev
- **I2C/SMBus/PMBus:** `pkg/i2c` - I2C device access
- **HWMON:** `pkg/hwmon` - Linux HWMON sensor interface
- **Thermal:** `pkg/thermal` - Thermal zones and cooling devices

### Backend Types

Services support multiple backends:
- `BackendTypeMock` - Mock backends for testing
- `BackendTypeGPIO` - GPIO-based control
- `BackendTypeI2C` - I2C/SMBus device control
- `BackendTypeHWMON` - Linux HWMON sensors

## Development Guidelines

### Memory Constraints

BMCs typically have 512MB RAM or less. The codebase is designed for minimal memory usage:
```go
// Targets set memory limits
debug.SetMemoryLimit(256 * 1024 * 1024)  // 256MB
```

### Documentation Policy

- **Package documentation:** In Go source via `doc.go` and comments (renders on pkg.go.dev)
- **Project documentation:** In `docs/` directory (lowercase file names)
- **README files:** Only in `targets/`, `dagger/`, and `webui/` directories
- **NO markdown files in packages** - use `doc.go` instead

### Error Handling

Services define domain-specific errors:
```go
var (
    ErrInvalidConfiguration = errors.New("invalid configuration")
    ErrNATSConnectionFailed = errors.New("failed to connect to NATS")
)
```

Wrap errors with context:
```go
return fmt.Errorf("%w: %w", ErrOperationFailed, err)
```

### Logging

Uses structured logging with `slog`:
```go
logger := log.GetGlobalLogger().With("service", serviceName)
logger.InfoContext(ctx, "Starting service", "version", version)
logger.ErrorContext(ctx, "Operation failed", "error", err)
```

### Observability

OpenTelemetry integration for:
- Distributed tracing across services
- Metrics collection (counters, histograms, gauges)
- Structured logging with correlation IDs

## Testing Patterns

### Mock Backends

Use mock backends for testing without hardware:
```go
config := powermgr.NewReliableMockConfig(false)  // Start powered off
config.OperationDelay = 0                        // Immediate API response
config.PowerStateDelay = 1 * time.Second         // 1s to reach final state
```

### Service Testing

Test services with in-process NATS:
```go
ipcConn := nats.InProcessServer(/* provider */)
nc, _ := nats.Connect("", nats.InProcessServer(ipcConn))
```

### State Machine Testing

Use state machine builders with test callbacks:
```go
sm, _ := state.NewPowerStateMachine("host-0")
sm.Fire(ctx, "power_on")
assert.Equal(t, "on", sm.State(ctx))
```

## Common Tasks

### Adding a New Service

1. Create service directory under `service/<name>/`
2. Implement `service.Service` interface
3. Add `doc.go` with package documentation
4. Register endpoints with NATS micro service
5. Add service to operator configuration
6. Update operator startup order if needed

### Adding Protobuf Messages

1. Edit or create `.proto` file in `schema/v1alpha1/`
2. Run `buf generate` to generate Go code
3. Import generated types from `api/gen/schema/v1alpha1`
4. Update service handlers to use new messages

### Porting to New Hardware

Follow `docs/porting.md` for step-by-step guide:
1. Create target directory under `targets/mainboards/<vendor>/<model>/`
2. Implement main.go with platform configuration
3. Configure GPIO pins, I2C devices, sensors
4. Implement power sequencing logic
5. Test with mock backends first, then real hardware

### Adding State Machines

Use the state machine builders:
```go
// Pre-built patterns
powerSM, _ := state.NewPowerStateMachine("host-0")
thermalSM, _ := state.NewThermalStateMachine("cpu-zone")
healthSM, _ := state.NewHealthStateMachine("component")
firmwareSM, _ := state.NewFirmwareUpdateStateMachine("bmc-fw")

// Custom machines with fluent builder
customSM, _ := state.NewBMCPowerBuilder("chassis-power").
    WithPowerOnAction(powerOnAction).
    WithPowerOffGuard(safeToShutdown).
    WithTimeout(60 * time.Second).
    Build()
```

## Important Files

- `go.mod` - Go module definition (requires Go 1.24+)
- `buf.yaml` - Buf configuration for protobuf linting
- `buf.gen.yaml` - Buf code generation configuration
- `CONTRIBUTING.md` - Contribution guidelines
- `docs/overview.md` - System overview and architecture
- `docs/architecture.md` - Detailed architecture with diagrams
- `docs/state.md` - State machine patterns and usage
- `docs/api.md` - API documentation and examples
- `docs/porting.md` - Platform porting guide

## Key Architectural Decisions

### Schema Separation

Sensor and thermal schemas are deliberately separated:
- **sensor.proto** focuses on sensing and measurement (raw data, readings, thresholds)
- **thermal.proto** focuses on thermal management (zones, cooling devices, PID control)
- Cross-references use string identifiers (sensor IDs, zone names)
- Services can import both schemas when integration is needed

See `SCHEMA_SEPARATION_SUMMARY.md` for detailed rationale.

### Service Communication

Services communicate exclusively through NATS IPC:
- No direct function calls between services
- Request/reply for synchronous operations with timeouts
- Publish/subscribe for events and notifications
- JetStream for persistent state and audit trails

### State Management

State machines handle component lifecycle:
- Host states: off → transitioning_on → on → transitioning_off → off
- Chassis states: powered_off → powered_on
- BMC states: initializing → ready → updating → maintenance
- Power operations trigger state transitions
- LED changes reflect state transitions

### Supervision and Fault Tolerance

The operator uses supervision trees (cirello.io/oversight):
- Automatic service restart on failure
- Configurable restart policies
- Graceful degradation when services fail
- Clean shutdown with proper ordering
