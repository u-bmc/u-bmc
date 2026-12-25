# u-bmc Codebase Documentation

A comprehensive guide for developers and contributors to the u-bmc (modern Baseboard Management Controller) project.

## Quick Navigation

Use the `@` syntax to reference these files directly in your conversations with Claude:

### Main Development Guides

- **@docs/llm-context/backend.md** - Go backend development (services, patterns, hardware)
- **@docs/llm-context/frontend.md** - WebUI development (TypeScript, SvelteKit, ConnectRPC)
- **@docs/llm-context/api.md** - API design and protocols (ConnectRPC, REST, IPC)

### Detailed Reference Guides

- **@docs/llm-context/go-patterns.md** - Go idioms, patterns, and best practices
- **@docs/llm-context/linting.md** - Code quality standards and golangci-lint rules
- **@docs/llm-context/services.md** - Service architecture and implementations
- **@docs/llm-context/hardware.md** - GPIO, I2C, HWMON integration
- **@docs/llm-context/protobuf.md** - Protobuf schema and code generation

### Additional Documentation

- **@docs/architecture.md** - Detailed system architecture
- **@docs/gpio.md** - GPIO package documentation
- **@docs/state.md** - State machine patterns
- **@docs/ipc.md** - IPC service design
- **@docs/sensormon.md** - Sensor monitoring
- **@docs/thermalmgr.md** - Thermal control and PID tuning
- **@docs/porting.md** - Adding new hardware platforms
- **@docs/integration_example.md** - Power/state orchestration walkthrough

## Project Overview

**u-bmc** is a modern, service-oriented Baseboard Management Controller written in Go. It emphasizes:

- **Service-oriented architecture**: Small, focused services with single responsibilities
- **Reliable communication**: Embedded NATS for inter-process communication (IPC)
- **Modern APIs**: ConnectRPC with HTTP/1.1, HTTP/2, HTTP/3 support
- **Hardware abstraction**: GPIO, I2C/SMBus/PMBus, HWMON, and platform abstractions
- **Production-grade**: Comprehensive error handling, observability, and fault tolerance

**Key Stats**:
- Go 1.24.0+ required
- Target platforms: ASPEED (AST2400/2500/2600), Nuvoton (NPCM7xx), and generic Linux systems
- API: ConnectRPC (primary) + REST transcoding via protobuf annotations
- State: Supervised services with automatic restart policies

### Core Technologies

| Component | Purpose | Package |
|-----------|---------|---------|
| **NATS** | Embedded IPC server | `nats-io/nats-server/v2` |
| **ConnectRPC** | RPC framework | `connectrpc.com/connect` |
| **Protobuf** | API schema & serialization | `google.golang.org/protobuf` |
| **Stateless FSM** | State machine implementation | `github.com/qmuntal/stateless` |
| **GPIO** | GPIO character device control | `warthog618/go-gpiocdev` |
| **OpenTelemetry** | Observability (tracing, metrics) | `go.opentelemetry.io/otel` |

## Architecture Overview

### System Layers

```
┌─────────────────────────────────────────────────────────┐
│                      Clients                             │
│         (Web UI, CLI, Tools, Management Systems)         │
└──────────────────────┬──────────────────────────────────┘
                       │
                       ▼
┌──────────────────────────────────────────────────────────┐
│                     websrv                               │
│         HTTPS + ConnectRPC/REST + TLS (HTTP/3)          │
└──────────────────────┬──────────────────────────────────┘
                       │
                       ▼
┌──────────────────────────────────────────────────────────┐
│             ipc (Embedded NATS Server)                   │
│        Request/Reply + Pub/Sub + JetStream               │
└────┬────┬────┬────┬────┬────┬────┬────┬────┬────────────┘
     │    │    │    │    │    │    │    │    │
     ▼    ▼    ▼    ▼    ▼    ▼    ▼    ▼    ▼
  statemgr  powermgr  thermalmgr  sensormon  ledmgr
  inventorymgr  usermgr  securitymgr  updatemgr  telemetry

Additional: ipmisrv, kvmsrv, consolesrv (planned)
```

For detailed architecture information, see **@docs/llm-context/services.md** and **@docs/architecture.md**.

## Directory Structure

```
u-bmc/
├── pkg/                    # Shared packages (GPIO, I2C, state, IPC, etc.)
├── service/                # Services (statemgr, powermgr, thermalmgr, etc.)
├── schema/v1alpha1/        # Protobuf API definitions
├── api/gen/                # Generated API code from protobuf
├── targets/mainboards/     # Hardware platform implementations
├── webui/                  # Web UI (SvelteKit + TypeScript)
├── docs/                   # Project documentation
│   └── llm-context/        # LLM-optimized context files
├── go.mod, go.sum          # Go module dependencies
├── buf.yaml                # Protobuf configuration
└── .golangci.yml           # Linter configuration
```

## Quick Start Guides

### Backend Development (Go)

See **@docs/llm-context/backend.md** for complete guide.

**Build and run**:
```bash
cd targets/mainboards/asus/iec
go build -o iec
sudo ./iec  # Requires root for hardware access
```

**Key concepts**:
- Service interface pattern
- Functional options for configuration
- IPC communication via NATS
- Hardware integration (GPIO, I2C, HWMON)
- Code quality with golangci-lint

### Frontend Development (TypeScript + SvelteKit)

See **@docs/llm-context/frontend.md** for complete guide.

**Development**:
```bash
cd webui
pnpm install
pnpm dev         # Start dev server
pnpm check       # Type checking
pnpm lint        # ESLint + Prettier
```

**Key concepts**:
- ConnectRPC for type-safe API calls
- Svelte 5 with runes for reactivity
- File-based routing
- OpenTelemetry integration

### API Development (Protobuf + ConnectRPC)

See **@docs/llm-context/api.md** and **@docs/llm-context/protobuf.md** for complete guides.

**Generate code**:
```bash
buf generate
```

**Key concepts**:
- Protobuf schema definitions
- ConnectRPC service implementation
- REST transcoding
- Authentication and authorization

## Development Workflow

### 1. Choose Your Area

- **Backend services**: See **@docs/llm-context/backend.md**
- **Web UI**: See **@docs/llm-context/frontend.md**
- **API design**: See **@docs/llm-context/api.md**
- **Hardware integration**: See **@docs/llm-context/hardware.md**

### 2. Follow Code Standards

- **Go code**: See **@docs/llm-context/go-patterns.md** and **@docs/llm-context/linting.md**
- **TypeScript code**: Strict mode, ESLint + Prettier
- **Protobuf**: See **@docs/llm-context/protobuf.md**

### 3. Run Quality Checks

```bash
# Go backend
golangci-lint run --timeout=10m
go build ./...

# TypeScript frontend
cd webui
pnpm check
pnpm lint
```

### 4. Follow Contribution Guidelines

- Use descriptive commit messages: `feat(powermgr): add force-off timeout`
- Add documentation for new features
- See `CONTRIBUTING.md` for details

## Common Tasks

### Add a New Service

1. See **@docs/llm-context/services.md** for service architecture
2. See **@docs/llm-context/go-patterns.md** for implementation patterns
3. Register service in operator
4. Add documentation

### Add Hardware Support

1. See **@docs/llm-context/hardware.md** for GPIO, I2C, HWMON patterns
2. Create platform configuration in `targets/mainboards/`
3. Test on actual hardware
4. See **@docs/porting.md** for detailed guide

### Modify API

1. Edit protobuf schema in `schema/v1alpha1/`
2. Run `buf generate` to regenerate code
3. Update service implementations
4. Update WebUI clients
5. See **@docs/llm-context/protobuf.md** for schema conventions

### Add UI Feature

1. Create new page/component in `webui/src/`
2. Use ConnectRPC clients for API calls
3. Follow TypeScript patterns in **@docs/llm-context/frontend.md**
4. Add tests and documentation

## Building & Testing

### Build Commands

```bash
# Build single platform (ARMv7)
cd targets/mainboards/asus/iec
GOOS=linux GOARCH=arm GOARM=7,softfloat go build -ldflags="-s -w" -o iec

# Build for development
go build -o iec

# Build WebUI
cd webui
pnpm build
```

### Testing

```bash
# Backend tests (when available)
go test -v ./...
go test -race ./...

# Frontend tests
cd webui
pnpm test
pnpm test:unit
pnpm test:e2e
```

## CI/CD

Workflows in `.github/workflows/`:
- **build.yml**: Build ASUS IEC platform for ARMv7
- **lint.yml**: Run golangci-lint checks
- **security.yml**: Security scanning
- **release.yml**: Build and release binaries

## Service Lifecycle

The **operator** service orchestrates all services:

1. **Initialization**: Mount points, logging, OpenTelemetry
2. **IPC Service**: Embedded NATS server starts first
3. **Core Services** (parallel): Power, sensors, thermal, state management
4. **Management Services**: Users, security, inventory, updates
5. **Protocol Services**: Web server, IPMI, KVM (optional)
6. **Graceful Shutdown** (reverse order): Maintains dependencies

See **@docs/llm-context/services.md** for detailed service descriptions.

## Key Design Principles

1. **Service Interface**: All services implement `Service` interface
2. **Single Responsibility**: Each service has focused purpose
3. **Functional Options**: Configuration via builder functions
4. **Error Wrapping**: Comprehensive error context
5. **Context Propagation**: Pass `context.Context` for cancellation
6. **Structured Logging**: Use zerolog with structured fields

See **@docs/llm-context/go-patterns.md** for implementation details.

## Communication Patterns

### Request/Reply (Synchronous)
- Service sends request via NATS, waits for reply
- Used for: state queries, immediate actions

### Pub/Sub (Asynchronous)
- Services broadcast events, subscribers react
- Used for: event notifications, monitoring

### JetStream (Persistent)
- Critical events persisted to streams
- Used for: audit trails, recovery

See **@docs/llm-context/api.md** for IPC communication examples.

## Documentation Structure

### LLM-Optimized Context (`docs/llm-context/`)

These files are optimized for AI assistants like Claude:

| File | Purpose | Reference With |
|------|---------|----------------|
| **backend.md** | Go development guide | `@docs/llm-context/backend.md` |
| **frontend.md** | WebUI development guide | `@docs/llm-context/frontend.md` |
| **api.md** | API design and protocols | `@docs/llm-context/api.md` |
| **go-patterns.md** | Go idioms and patterns | `@docs/llm-context/go-patterns.md` |
| **linting.md** | Code quality standards | `@docs/llm-context/linting.md` |
| **services.md** | Service architecture | `@docs/llm-context/services.md` |
| **hardware.md** | Hardware integration | `@docs/llm-context/hardware.md` |
| **protobuf.md** | Protobuf schema | `@docs/llm-context/protobuf.md` |

### Detailed Documentation (`docs/`)

Human-readable guides for specific topics:
- **architecture.md** - System architecture
- **gpio.md** - GPIO package details
- **state.md** - State machine patterns
- **ipc.md** - IPC service design
- **sensormon.md** - Sensor monitoring
- **thermalmgr.md** - Thermal control
- **porting.md** - Adding new platforms
- **integration_example.md** - Integration walkthrough

## External Resources

- **NATS**: https://docs.nats.io/
- **ConnectRPC**: https://connectrpc.com/
- **Protobuf**: https://developers.google.com/protocol-buffers
- **GPIO**: https://www.kernel.org/doc/html/latest/userspace-api/gpio/chardev.html
- **SvelteKit**: https://kit.svelte.dev/
- **Svelte 5**: https://svelte-5-preview.vercel.app/

## Contributing

See `CONTRIBUTING.md` for:
- Bug reports and feature requests
- Pull request process
- Code review guidelines
- Community guidelines

## Versioning

- **Current**: v1alpha1 (unstable API, may change)
- **Commit format**: `feat(service): description` (see `VERSIONING.md`)
- **Semantic versioning**: See `RELEASING.md`

## License

BSD-3-Clause (see `LICENSE`)

---

**Project Status**: Alpha (v1alpha1)
**Last Updated**: January 2025
**Maintainer**: u-bmc project

## Getting Help

- **GitHub Issues**: https://github.com/u-bmc/u-bmc/issues
- **Discussions**: https://github.com/u-bmc/u-bmc/discussions
- **Documentation**: Start with the main guides above

## Context for AI Assistants

When working with Claude or other AI assistants on this project:

1. **Reference specific guides** using the `@` syntax:
   - For backend work: `@docs/llm-context/backend.md`
   - For frontend work: `@docs/llm-context/frontend.md`
   - For API work: `@docs/llm-context/api.md`

2. **Follow established patterns**:
   - All Go code must pass `golangci-lint run`
   - Services use functional options pattern
   - Hardware access via abstraction packages

3. **Maintain quality**:
   - Comprehensive error handling
   - Structured logging
   - Context propagation
   - Type safety (Go and TypeScript)

4. **Consult detailed guides** for specific topics:
   - Hardware: `@docs/llm-context/hardware.md`
   - Linting: `@docs/llm-context/linting.md`
   - Services: `@docs/llm-context/services.md`
