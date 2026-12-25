# Code Quality and Linting Standards

Reference this file with: `@docs/llm-context/linting.md`

This document covers golangci-lint rules and code quality standards enforced in u-bmc.

## golangci-lint Standards

The project enforces strict linting rules via `.golangci.yml`. All code must pass `golangci-lint run` without errors before merging.

### Running the Linter

```bash
# Run all linters (required before commit)
golangci-lint run --timeout=10m

# Run on specific path
golangci-lint run ./pkg/...

# Run with auto-fix (limited fixes)
golangci-lint run --fix

# Run gofumpt formatting
gofumpt -l -w .
```

## Enabled Linters (38 total)

| Linter | Purpose | Key Rules |
|--------|---------|-----------|
| **errcheck** | Unchecked errors | All error returns must be checked or explicitly ignored with `_ =` |
| **errorlint** | Error handling | Use `errors.Is()` / `errors.As()` instead of `==` or type assertions |
| **contextcheck** | Context propagation | Pass context.Context through function calls |
| **staticcheck** | Static analysis | Catches common bugs, dead code, and inefficiencies |
| **unused** | Unused code | Remove or justify unused functions/variables |
| **revive** | Style enforcement | 30+ rules for Go best practices |
| **gosec** | Security issues | Detects potential security vulnerabilities |
| **godot** | Comment formatting | Comments must end with proper punctuation |
| **gofumpt** | Strict formatting | Enforces stricter formatting than gofmt |
| **goconst** | String constants | Repeated strings (3+) should be constants |
| **funlen** | Function length | Functions limited to 200 lines |
| **gochecknoglobals** | Global variables | Avoid global mutable state |
| **dupword** | Duplicate words | Catches typos in comments/strings |
| **misspell** | Spelling | US English spelling in comments |

## Critical Rules to Follow

### 1. Error Checking (errcheck)

Every error return must be handled:

```go
// ❌ BAD - unchecked error
defer conn.Close()
conn.Write(data)

// ✅ GOOD - error checked
defer func() {
    if err := conn.Close(); err != nil {
        log.Error().Err(err).Msg("failed to close connection")
    }
}()
if _, err := conn.Write(data); err != nil {
    return fmt.Errorf("write failed: %w", err)
}

// ✅ ACCEPTABLE - explicitly ignored (with justification)
_ = conn.Close() // Connection will be garbage collected
```

### 2. Error Comparison (errorlint)

Use `errors.Is()` and `errors.As()` for wrapped errors:

```go
// ❌ BAD - fails on wrapped errors
if err == io.EOF {
    // ...
}
if pathErr, ok := err.(*os.PathError); ok {
    // ...
}

// ✅ GOOD - works with wrapped errors
if errors.Is(err, io.EOF) {
    // ...
}
var pathErr *os.PathError
if errors.As(err, &pathErr) {
    // Access pathErr.Path, pathErr.Err, etc.
}
```

### 3. Context Propagation (contextcheck)

Pass context through function chains:

```go
// ❌ BAD - creates new context, loses cancellation
func handler(req Request) {
    ctx := context.Background()
    doWork(ctx)
}

// ✅ GOOD - propagates context
func handler(ctx context.Context, req Request) {
    doWork(ctx)
}

// ✅ ACCEPTABLE - justified with nolint
func handler(req Request) {
    //nolint:contextcheck // Context derived from telemetry
    ctx := telemetry.ContextFromRequest(req)
    doWork(ctx)
}
```

### 4. Comment Formatting (godot)

All comments must end with proper punctuation:

```go
// ❌ BAD
// This function does something

// ✅ GOOD
// This function does something.

// ✅ GOOD - Exception for lists
// Features:
// - Power management
// - Thermal control
```

### 5. String Constants (goconst)

Define constants for repeated strings (3+ occurrences):

```go
// ❌ BAD - repeated string literal
log.Info().Msg("power on")
// ... elsewhere ...
log.Info().Msg("power on")
log.Info().Msg("power on")

// ✅ GOOD
const operationPowerOn = "power on"
log.Info().Msg(operationPowerOn)
```

### 6. Security (gosec)

Address security warnings or justify with nolint:

```go
// ❌ BAD - potential integer overflow
func convert(val int64) uint32 {
    return uint32(val)
}

// ✅ GOOD - bounds checking
func convert(val int64) (uint32, error) {
    if val < 0 || val > math.MaxUint32 {
        return 0, fmt.Errorf("value %d out of range", val)
    }
    return uint32(val), nil
}

// ✅ ACCEPTABLE - justified with nolint
//nolint:gosec // G115: VNC protocol requires int32, value validated at source
func vnc(width int64) int32 {
    return int32(width)
}
```

### 7. Function Length (funlen)

Keep functions under 200 lines (statements unlimited):

```go
// If function exceeds 200 lines:
// 1. Split into logical sub-functions
// 2. Extract configuration/data to separate structures
// 3. Use nolint ONLY for configuration functions

//nolint:funlen // Hardware sensor configuration table
func createSensorConfig() []SensorDefinition {
    return []SensorDefinition{
        // ... 300+ lines of sensor definitions ...
    }
}
```

### 8. Global Variables (gochecknoglobals)

Avoid global mutable state:

```go
// ❌ BAD - global mutable state
var counter int

// ✅ GOOD - local state or inject dependencies
type Service struct {
    counter int
}

// ✅ ACCEPTABLE - read-only constants
//nolint:gochecknoglobals // USB HID keyboard descriptor (binary specification)
var keyboardReportDescriptor = []byte{0x05, 0x01, ...}
```

### 9. Unused Code (unused)

Remove or document unused functions:

```go
// ❌ BAD - unused function with no explanation
func helperFunc() {}

// ✅ GOOD - remove if truly unused

// ✅ ACCEPTABLE - planned for future use
//nolint:unused // TODO: wire up when implementing feature XYZ
func helperFunc() {}
```

### 10. Duplicate Imports (staticcheck)

Don't import the same package twice:

```go
// ❌ BAD
import (
    v1alpha1 "github.com/u-bmc/u-bmc/api/gen/schema/v1alpha1"
    schemav1alpha1 "github.com/u-bmc/u-bmc/api/gen/schema/v1alpha1"
)

// ✅ GOOD - single import
import (
    v1alpha1 "github.com/u-bmc/u-bmc/api/gen/schema/v1alpha1"
)
```

## Using nolint Directives

When suppressing linter warnings, always include justification:

```go
// ✅ GOOD - specific linter with reason
//nolint:gosec // G304: File path is from trusted configuration only

// ✅ GOOD - multiple linters
//nolint:gosec,errcheck // Intentional for mock implementation

// ❌ BAD - no justification
//nolint:all

// ❌ BAD - disables all linters
//nolint
```

## Common Patterns

### Error Wrapping Chain

```go
func (s *Service) Operation(ctx context.Context, id string) error {
    if err := s.validate(id); err != nil {
        return fmt.Errorf("validation failed for %s: %w", id, err)
    }

    result, err := s.execute(ctx, id)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {
            return fmt.Errorf("operation timed out for %s: %w", id, err)
        }
        return fmt.Errorf("execution failed for %s: %w", id, err)
    }

    return nil
}
```

### Deferred Cleanup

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

## See Also

- @docs/llm-context/go-patterns.md - Go development patterns
- `.golangci.yml` - Full linter configuration
