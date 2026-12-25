# Go Development Patterns for u-bmc

Reference this file with: `@docs/llm-context/go-patterns.md`

This document covers Go idioms, patterns, and conventions used throughout the u-bmc codebase.

## Modern Go Requirements

- **Go 1.24.0+** required (check `go.mod`)
- Modern Go idioms (generics, errors.Is/As, any instead of interface{})
- Strict type safety and error handling

## Core Patterns

### Service Interface Pattern

Every service must implement the `Service` interface:

```go
package myservice

import (
    "context"
    "github.com/nats-io/nats.go"
)

type MyService struct {
    name string
    // ... other fields
}

func (s *MyService) Name() string {
    return s.name
}

func (s *MyService) Run(ctx context.Context, ipcConn nats.InProcessConnProvider) error {
    // Connect to IPC
    conn, err := ipcConn.InProcessConn()
    if err != nil {
        return err
    }
    defer conn.Close()

    // Subscribe to subjects
    sub, err := conn.Subscribe("myservice.>", func(msg *nats.Msg) {
        // Handle message
    })
    if err != nil {
        return err
    }
    defer sub.Unsubscribe()

    // Run until context canceled
    <-ctx.Done()
    return ctx.Err()
}
```

### Functional Options Pattern

All services use the options pattern for configuration:

```go
// Define option type
type Option func(*service) error

// Constructor
func New(opts ...Option) (*service, error) {
    s := &service{defaultValue: "default"}
    for _, opt := range opts {
        if err := opt(s); err != nil {
            return nil, err
        }
    }
    return s, nil
}

// Option functions
func WithName(name string) Option {
    return func(s *service) error {
        s.name = name
        return nil
    }
}

func WithPort(port int) Option {
    return func(s *service) error {
        if port < 1 || port > 65535 {
            return fmt.Errorf("invalid port: %d", port)
        }
        s.port = port
        return nil
    }
}
```

### Error Handling

Modern error handling patterns:

```go
// Wrap errors with context using fmt.Errorf
if err != nil {
    return fmt.Errorf("failed to read GPIO line %s: %w", lineName, err)
}

// Use errors.Is() for checking wrapped errors
if errors.Is(err, gpio.ErrLineNotFound) {
    // Handle specific error
}

// Use errors.As() for type assertions
var configErr *config.ValidationError
if errors.As(err, &configErr) {
    // Access fields from configErr
}
```

**Error Guidelines**:
- Always wrap errors with contextual information
- Use `%w` verb to preserve error chains
- Return errors with service context (which operation, which resource)
- Include relevant identifiers (line names, sensor IDs, etc.)

**Define service-specific errors** at package level:
```go
var (
    ErrInvalidState = errors.New("invalid state for operation")
    ErrTimeout = errors.New("operation timed out")
    ErrHardwareFault = errors.New("hardware fault detected")
)
```

**Deferred cleanup with error checking**:
```go
file, err := os.Open(path)
if err != nil {
    return err
}
defer func() {
    if err := file.Close(); err != nil {
        log.Error().Err(err).Str("path", path).Msg("failed to close file")
    }
}()
```

### Context Usage

Always propagate context for cancellation:

```go
// Accept context as first parameter
func (s *Service) PerformOperation(ctx context.Context, params Params) error {
    // Check for cancellation
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
    }

    // Pass context to sub-operations
    result, err := s.client.Request(ctx, "subject", data)
    if err != nil {
        return fmt.Errorf("request failed: %w", err)
    }

    return nil
}

// Use context with timeouts
ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
defer cancel()
```

### Logging

Use structured logging throughout:

```go
import "github.com/rs/zerolog/log"

// Add context to logger
logger := log.With().
    Str("service", "powermgr").
    Str("operation", "power-on").
    Logger()

// Log with structured fields
logger.Info().
    Str("target", "host").
    Dur("duration", elapsed).
    Msg("power operation completed")

// Error logging
logger.Error().
    Err(err).
    Str("gpio_line", lineName).
    Msg("failed to set GPIO line")
```

## IPC Communication Patterns

### Request/Reply

```go
// Service A sends request
msg := &pb.PowerRequest{...}
data, _ := proto.Marshal(msg)
reply, err := conn.Request("powermgr.host.0.action", data, timeout)
if err != nil {
    return err
}
var resp pb.PowerResponse
proto.Unmarshal(reply.Data, &resp)
```

### Pub/Sub

```go
// Service A publishes event
msg := &pb.StateChangedEvent{...}
data, _ := proto.Marshal(msg)
conn.Publish("statemgr.events.state_changed", data)

// Service B subscribes
sub, _ := conn.Subscribe("statemgr.events.>", func(msg *nats.Msg) {
    var event pb.StateChangedEvent
    proto.Unmarshal(msg.Data, &event)
    // Handle event
})
```

### Callback Error Handling

```go
// In powermgr, callbacks return errors that must be checked
if b.callbacks != nil && b.callbacks.OnPowerOn != nil {
    if err := b.callbacks.OnPowerOn(componentName, EventPowerOn, nil); err != nil {
        log.Error().Err(err).Str("component", componentName).Msg("power on callback failed")
    }
}
```

## Code Style

- **Formatting**: Use `gofumpt` (stricter than gofmt) for automatic formatting
- **Import grouping**: Standard library first, then third-party packages, then local packages
- **Naming**: PascalCase for exported types/methods, camelCase for unexported
- **Comments**: Add godoc comments for all public APIs and complex logic
- **File organization**: Place related functionality in logically named files

## Testing Patterns

Currently in alpha - comprehensive testing infrastructure is planned.

**When tests are added**:
- Use table-driven tests for multiple input/output scenarios
- Use `*_test` package suffix for black-box testing
- Include detailed error messages comparing expected vs. actual
- Test all public APIs and error paths
- Mock IPC calls for service testing

**Test commands**:
```bash
go test -v ./...                    # Run all tests
go test -v -run=TestName ./pkg/...  # Run specific test
go test -race ./...                 # Run with race detector
```

## Modern Go Features

u-bmc uses modern Go idioms (Go 1.24.0+):

- **Type parameters**: Use generics for type-safe abstractions
- **Error handling**: `errors.Is()` and `errors.As()` instead of type assertions
- **Type aliases**: Use `any` instead of `interface{}`
- **Context**: Pass `context.Context` for cancellation and timeouts
- **Structured logging**: Use `log/slog` with structured fields (via zerolog integration)

## Building

**Build a single platform**:
```bash
cd targets/mainboards/asus/iec
GOOS=linux GOARCH=arm GOARM=7,softfloat go build -ldflags="-s -w" -o iec
```

**Build for development**:
```bash
cd targets/mainboards/asus/iec
go build -o iec
```

**Build all packages**:
```bash
go build ./...
```

## See Also

- @docs/llm-context/linting.md - Code quality and linting rules
- @docs/llm-context/services.md - Service implementation details
- @docs/llm-context/hardware.md - Hardware integration patterns
