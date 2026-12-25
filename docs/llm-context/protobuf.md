# Protobuf Schema and API Generation

Reference this file with: `@docs/llm-context/protobuf.md`

This document covers protobuf schema conventions, code generation, and API design patterns.

## Schema Location

All API definitions are in `schema/v1alpha1/*.proto`:

```
schema/v1alpha1/
├── power.proto        # Power management RPCs
├── state.proto        # State machine definitions
├── sensor.proto       # Sensor monitoring
├── thermal.proto      # Thermal control
├── led.proto          # LED control
├── user.proto         # User management
├── host.proto         # Host management
├── chassis.proto      # Chassis operations
├── managementcontroller.proto  # BMC operations
└── ...
```

## Code Generation

Generate Go and TypeScript code from protobuf definitions:

```bash
# Install buf if not present
go install github.com/bufbuild/buf/cmd/buf@latest

# Generate code (Go + TypeScript + Connect)
buf generate

# Output locations:
# - Go: api/gen/go/v1alpha1/*.pb.go
# - TypeScript: webui/src/lib/gen/v1alpha1/*_pb.ts
```

Configuration in `buf.gen.yaml`:

```yaml
version: v2
plugins:
  # Go protobuf + vtproto
  - remote: buf.build/protocolbuffers/go
    out: api/gen/go
    opt: paths=source_relative

  # ConnectRPC Go
  - remote: buf.build/connectrpc/go
    out: api/gen/go
    opt: paths=source_relative

  # TypeScript protobuf
  - remote: buf.build/bufbuild/es
    out: webui/src/lib/gen
    opt: target=ts

  # ConnectRPC TypeScript
  - remote: buf.build/connectrpc/es
    out: webui/src/lib/gen
    opt: target=ts
```

## Schema Conventions

### Service Definition

```protobuf
syntax = "proto3";

package bmc.v1alpha1;

import "google/api/annotations.proto";

// Power management service
service PowerService {
  // Power on a target
  rpc PowerOn(PowerOnRequest) returns (PowerOnResponse) {
    option (google.api.http) = {
      post: "/api/v1alpha1/power/on"
      body: "*"
    };
  }

  // Get current power state
  rpc GetPowerState(GetPowerStateRequest) returns (PowerState) {
    option (google.api.http) = {
      get: "/api/v1alpha1/power/state"
    };
  }
}

message PowerOnRequest {
  // Target to power on (e.g., "host", "chassis")
  string target = 1;

  // Force power on even if already on
  bool force = 2;
}

message PowerOnResponse {
  // New power state after operation
  PowerState state = 1;

  // Optional message about the operation
  string message = 2;
}
```

### REST Annotations

Use `google.api.http` annotations for REST transcoding:

```protobuf
import "google/api/annotations.proto";

service SensorService {
  // GET /api/v1alpha1/sensors
  rpc ListSensors(ListSensorsRequest) returns (ListSensorsResponse) {
    option (google.api.http) = {
      get: "/api/v1alpha1/sensors"
    };
  }

  // GET /api/v1alpha1/sensors/{id}
  rpc GetSensor(GetSensorRequest) returns (Sensor) {
    option (google.api.http) = {
      get: "/api/v1alpha1/sensors/{id}"
    };
  }

  // POST /api/v1alpha1/sensors
  rpc CreateSensor(CreateSensorRequest) returns (Sensor) {
    option (google.api.http) = {
      post: "/api/v1alpha1/sensors"
      body: "*"
    };
  }
}
```

### Enums and Constants

```protobuf
enum PowerState {
  POWER_STATE_UNSPECIFIED = 0;
  POWER_STATE_OFF = 1;
  POWER_STATE_ON = 2;
  POWER_STATE_CYCLING = 3;
  POWER_STATE_ERROR = 4;
}

enum SensorType {
  SENSOR_TYPE_UNSPECIFIED = 0;
  SENSOR_TYPE_TEMPERATURE = 1;
  SENSOR_TYPE_VOLTAGE = 2;
  SENSOR_TYPE_CURRENT = 3;
  SENSOR_TYPE_POWER = 4;
  SENSOR_TYPE_FAN = 5;
}
```

### Field Naming

- Use `snake_case` for field names (converted to camelCase in TypeScript, PascalCase in Go)
- Include units in field names where ambiguous: `timeout_seconds`, `temperature_celsius`
- Use descriptive names: `target_temperature` not just `temp`

## Using Generated Code

### Go Service Implementation

```go
import (
    powerv1 "github.com/u-bmc/u-bmc/api/gen/go/v1alpha1"
    "connectrpc.com/connect"
)

type powerService struct {
    manager *powermgr.Manager
}

func (s *powerService) PowerOn(
    ctx context.Context,
    req *connect.Request[powerv1.PowerOnRequest],
) (*connect.Response[powerv1.PowerOnResponse], error) {
    // Implement RPC
    state, err := s.manager.PowerOn(ctx, req.Msg.Target, req.Msg.Force)
    if err != nil {
        return nil, connect.NewError(connect.CodeInternal, err)
    }

    return connect.NewResponse(&powerv1.PowerOnResponse{
        State: state,
    }), nil
}
```

### TypeScript Client Usage

```typescript
import { createPromiseClient } from "@connectrpc/connect";
import { PowerService } from "$lib/gen/v1alpha1/power_connect";

const client = createPromiseClient(PowerService, transport);

// Type-safe RPC call
const response = await client.powerOn({
  target: "host",
  force: false,
});

console.log("New state:", response.state);
```

## API Versioning

- Current API version: `v1alpha1` (unstable, may change)
- Schema changes should maintain backward compatibility within v1alpha1
- Breaking changes will move to v1beta1 or v1
- See `VERSIONING.md` for detailed policy

## API Base Path

All endpoints are served under: `/api/v1alpha1/`

## Generated Code Location

Auto-generated from protobuf definitions via `buf`. Do not edit manually.

```
api/gen/schema/v1alpha1/
├── *.pb.go              # Protobuf message definitions
├── *.connect.go         # ConnectRPC client/server interfaces
└── *.pb.validate.go     # Protobuf validation
```

## Common Protobuf Files

| File | Purpose |
|------|---------|
| **system.proto** | System information and control |
| **host.proto** | Host power, state, and management |
| **chassis.proto** | Chassis infrastructure and power |
| **managementcontroller.proto** | BMC/management controller operations |
| **sensor.proto** | Sensor data types and queries |
| **thermal.proto** | Thermal zones, fan control, PID profiles |
| **asset.proto** | Inventory and component metadata |
| **user.proto** | User accounts and authentication |
| **led.proto** | LED control and status |
| **firmware.proto** | Firmware versions and updates |
| **contact.proto**, **location.proto**, **specs.proto** | Supporting types |

## See Also

- @docs/api.md - API endpoints and authentication
- `buf.yaml` - Buf configuration
- `buf.gen.yaml` - Code generation configuration
