# Backend Development (Go)

Reference this file with: `@docs/llm-context/backend.md`

This document is your main guide for Go backend development in u-bmc, covering architecture, services, and hardware integration.

## Quick Start

**Prerequisites**:
- Go 1.24.0+ required
- Linux with GPIO, I2C, and HWMON support
- Familiarity with service-oriented architecture

**Build and run**:
```bash
cd targets/mainboards/asus/iec
go build -o iec
sudo ./iec  # Requires root for hardware access
```

## Architecture Overview

u-bmc is a service-oriented BMC with the following layers:

```
┌─────────────────────────────────────────────────────────┐
│                   API Layer (websrv)                     │
│              ConnectRPC + REST over HTTPS                │
└──────────────────────┬──────────────────────────────────┘
                       │
                       ▼
┌──────────────────────────────────────────────────────────┐
│               IPC Layer (NATS)                           │
│        Request/Reply + Pub/Sub + JetStream               │
└────┬────┬────┬────┬────┬────┬────┬────┬────┬────────────┘
     │    │    │    │    │    │    │    │    │
     ▼    ▼    ▼    ▼    ▼    ▼    ▼    ▼    ▼
┌──────────────────────────────────────────────────────────┐
│                 Service Layer                            │
│  statemgr  powermgr  thermalmgr  sensormon  ledmgr       │
└────┬────┬────┬────┬────┬────┬────┬────┬────┬────────────┘
     │    │    │    │    │    │    │    │    │
     ▼    ▼    ▼    ▼    ▼    ▼    ▼    ▼    ▼
┌──────────────────────────────────────────────────────────┐
│               Hardware Abstraction                       │
│          GPIO    I2C    HWMON    Thermal                 │
└──────────────────────────────────────────────────────────┘
```

## Directory Structure

```
u-bmc/
├── pkg/              # Shared packages (GPIO, I2C, state, IPC, etc.)
├── service/          # Services (statemgr, powermgr, thermalmgr, etc.)
├── schema/           # Protobuf API definitions (v1alpha1)
├── api/              # Generated API code from protobuf
└── targets/          # Hardware platform implementations
```

## Core Technologies

| Component | Purpose | Package |
|-----------|---------|---------|
| **NATS** | Embedded IPC server | `nats-io/nats-server/v2` |
| **ConnectRPC** | RPC framework | `connectrpc.com/connect` |
| **Protobuf** | API schema & serialization | `google.golang.org/protobuf` |
| **Stateless FSM** | State machine implementation | `github.com/qmuntal/stateless` |
| **GPIO** | GPIO character device control | `warthog618/go-gpiocdev` |
| **OpenTelemetry** | Observability (tracing, metrics) | `go.opentelemetry.io/otel` |

## Development Workflow

### 1. Understand the Service Architecture

See **@docs/llm-context/services.md** for:
- Service responsibilities and dependencies
- Service lifecycle and supervision
- IPC communication patterns
- Configuration via functional options

**Key services**:
- **operator**: Orchestrates all services
- **ipc**: Embedded NATS server for communication
- **statemgr**: State machines for hosts/chassis/BMC
- **powermgr**: Physical power operations (GPIO/I2C)
- **thermalmgr**: PID-based fan control
- **sensormon**: Sensor polling and thresholds
- **ledmgr**: LED control
- **websrv**: HTTPS API endpoint

### 2. Follow Go Patterns and Idioms

See **@docs/llm-context/go-patterns.md** for:
- Service interface pattern
- Functional options pattern
- Error handling and wrapping
- Context propagation
- Structured logging
- IPC communication patterns

**Quick example**:
```go
// Service interface
type MyService struct {
    name string
}

func (s *MyService) Name() string {
    return s.name
}

func (s *MyService) Run(ctx context.Context, ipcConn nats.InProcessConnProvider) error {
    conn, err := ipcConn.InProcessConn()
    if err != nil {
        return err
    }
    defer conn.Close()

    // Subscribe to IPC subjects
    sub, err := conn.Subscribe("myservice.>", s.handleMessage)
    if err != nil {
        return err
    }
    defer sub.Unsubscribe()

    <-ctx.Done()
    return ctx.Err()
}
```

### 3. Adhere to Code Quality Standards

See **@docs/llm-context/linting.md** for:
- golangci-lint rules (38 enabled linters)
- Critical rules (errcheck, errorlint, contextcheck, etc.)
- Using nolint directives correctly
- Common code quality patterns

**Run linter before committing**:
```bash
golangci-lint run --timeout=10m
```

### 4. Integrate with Hardware

See **@docs/llm-context/hardware.md** for:
- GPIO operations (power, reset, LEDs)
- I2C/SMBus/PMBus communication
- HWMON sensor integration
- Thermal control with PID
- State machines with hardware callbacks

**Quick GPIO example**:
```go
// Toggle power button (200ms press)
err := gpio.ToggleGPIO("/dev/gpiochip0", "power-button-0", 200*time.Millisecond)

// Read power-good status
isOn, err := gpio.GetGPIO("/dev/gpiochip0", "power-good-0")
```

### 5. Define APIs with Protobuf

See **@docs/llm-context/protobuf.md** for:
- Protobuf schema conventions
- Code generation with buf
- REST annotations
- Using generated code in Go

**Generate code**:
```bash
buf generate
```

## Building and Testing

### Build Commands

```bash
# Build single platform
cd targets/mainboards/asus/iec
GOOS=linux GOARCH=arm GOARM=7,softfloat go build -ldflags="-s -w" -o iec

# Build for development
go build -o iec

# Build all packages
go build ./...
```

### Testing

```bash
# Run all tests (when available)
go test -v ./...

# Run with race detector
go test -race ./...

# Run specific test
go test -v -run=TestName ./pkg/...
```

### CI/CD

Workflows in `.github/workflows/`:
- **build.yml**: Build ASUS IEC platform for ARMv7
- **lint.yml**: Run golangci-lint checks
- **security.yml**: Security scanning
- **release.yml**: Build and release binaries

## Common Tasks

### Add a New Service

1. Create `service/newservice/` directory
2. Implement Service interface in `service.go`
3. Add functional options in `options.go`
4. Add package documentation in `doc.go`
5. Register in operator
6. Update documentation

### Add a New GPIO Line

1. Find stable GPIO line name from device tree
2. Add to powermgr or ledmgr configuration
3. Set active state (high/low) correctly
4. Test with gpio CLI tools first

### Add a New Sensor

1. Define sensor in target's `createSensorConfig()`
2. Add SensorDefinition with hwmon/I2C backend
3. Configure thresholds and context
4. Test sensor reading

### Modify Protobuf Schema

1. Edit schema file in `schema/v1alpha1/`
2. Run `buf generate` to regenerate code
3. Update service implementations
4. Update documentation

## Debugging Tips

### GPIO Troubleshooting

```bash
# Verify GPIO chip exists
ls -la /dev/gpiochip*

# Check line names
gpioinfo /dev/gpiochip0

# Verify permissions
sudo gpioinfo /dev/gpiochip0
```

### I2C Troubleshooting

```bash
# List I2C buses
i2cdetect -l

# Scan bus for devices
i2cdetect -y 1

# Read register
i2cget -y 1 0x58 0x8b w
```

### HWMON Troubleshooting

```bash
# List hwmon devices
ls -la /sys/class/hwmon/

# Check device name
cat /sys/class/hwmon/hwmon0/name

# Read temperature
cat /sys/class/hwmon/hwmon0/temp1_input
```

### Service Debugging

- Enable verbose logging via service options
- Use OpenTelemetry exporters for tracing
- Check IPC message flow with NATS CLI tools
- Verify service startup order in operator

## Contributing

1. Follow contribution guide (`CONTRIBUTING.md`)
2. Use descriptive commit messages (imperative, lowercase)
3. Run linter before committing
4. Add documentation for new features
5. Test changes manually (comprehensive tests TBD)

### Commit Message Format

```
feat(powermgr): add force-off timeout support
fix(thermal): correct PID integral windup
docs(sensor): update hwmon configuration guide
refactor(gpio): simplify line request API
```

## Reference Documentation

### Quick Links

- **@docs/llm-context/services.md** - Service architecture
- **@docs/llm-context/go-patterns.md** - Go development patterns
- **@docs/llm-context/linting.md** - Code quality standards
- **@docs/llm-context/hardware.md** - Hardware integration
- **@docs/llm-context/protobuf.md** - API schema

### Detailed Docs

- **@docs/architecture.md** - System architecture
- **@docs/gpio.md** - GPIO package details
- **@docs/state.md** - State machine patterns
- **@docs/ipc.md** - IPC service design
- **@docs/sensormon.md** - Sensor monitoring
- **@docs/thermalmgr.md** - Thermal control
- **@docs/porting.md** - Adding new platforms

## See Also

- @docs/llm-context/api.md - API design and protocols
- @docs/llm-context/frontend.md - WebUI development
- `CONTRIBUTING.md` - Contribution guidelines
- `VERSIONING.md` - Versioning policy
