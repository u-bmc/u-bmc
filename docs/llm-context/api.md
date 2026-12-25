# API Design and Protocols

Reference this file with: `@docs/llm-context/api.md`

This document covers the u-bmc API architecture, ConnectRPC protocol, REST endpoints, and authentication.

## API Overview

u-bmc uses **ConnectRPC** as the primary RPC framework with automatic REST transcoding via protobuf annotations.

**Key Features**:
- Modern RPC over HTTP/1.1, HTTP/2, and HTTP/3
- Automatic REST endpoint generation from protobuf
- Type-safe clients for Go and TypeScript
- Built-in streaming support
- Comprehensive error handling

## Protocol Stack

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
```

### HTTP Protocol Support

```
HTTP/3 (QUIC) - Primary
  ↓ (fallback)
HTTP/2 (TLS)
  ↓ (fallback)
HTTP/1.1 (TLS/redirect)
```

## ConnectRPC Protocol

Primary API mechanism. Base path: `/api/v1alpha1/`

### Example Request (HTTP/2)

```
POST /api/v1alpha1.Host/ChangeState HTTP/2.0
Host: bmc.local:8443
Content-Type: application/proto

[binary protobuf data]
```

### Example Response

```
HTTP/2.0 200 OK
Content-Type: application/proto

[binary protobuf data]
```

### Go Client Example

```go
import (
    "connectrpc.com/connect"
    powerv1 "github.com/u-bmc/u-bmc/api/gen/go/v1alpha1"
)

// Create transport
transport := &http.Client{
    Transport: &http2.Transport{
        TLSClientConfig: tlsConfig,
    },
}

// Create client
client := powerv1.NewPowerServiceClient(
    transport,
    "https://bmc.local:8443",
)

// Make RPC call
req := connect.NewRequest(&powerv1.PowerOnRequest{
    Target: "host",
    Force:  false,
})
resp, err := client.PowerOn(ctx, req)
if err != nil {
    log.Fatal(err)
}
fmt.Println("New state:", resp.Msg.State)
```

### TypeScript Client Example

```typescript
import { createPromiseClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { PowerService } from "$lib/gen/v1alpha1/power_connect";

// Create transport
const transport = createConnectTransport({
  baseUrl: "https://bmc.local:8443/api",
});

// Create client
const client = createPromiseClient(PowerService, transport);

// Make RPC call
const response = await client.powerOn({
  target: "host",
  force: false,
});
console.log("New state:", response.state);
```

## REST Transcoding

Automatically generated REST endpoints from protobuf HTTP annotations.

### Common REST Patterns

```
GET    /api/v1alpha1/hosts/0              # Get host state
POST   /api/v1alpha1/hosts/0/actions      # Execute action
GET    /api/v1alpha1/sensors              # List sensors
GET    /api/v1alpha1/sensors/{id}         # Get sensor
PUT    /api/v1alpha1/thermal-zones/{zone}/target-temperature
DELETE /api/v1alpha1/users/{username}
```

### REST Example (curl)

```bash
# Get host state
curl -k https://bmc.local:8443/api/v1alpha1/hosts/0

# Power on host
curl -k -X POST https://bmc.local:8443/api/v1alpha1/hosts/0/actions \
  -H "Content-Type: application/json" \
  -d '{"action": "POWER_ON"}'

# List sensors
curl -k https://bmc.local:8443/api/v1alpha1/sensors
```

## Authentication & Authorization

### Authentication Methods

- **Session cookies**: Web UI authentication
- **Bearer tokens**: API client authentication
- **Mutual TLS**: Certificate-based authentication (optional)

### Authorization

- **RBAC**: Role-based access control via securitymgr
- **Roles**: Administrator, Operator, ReadOnly
- **Permissions**: Per-resource access control

### Example with Bearer Token

```bash
curl -k https://bmc.local:8443/api/v1alpha1/hosts/0 \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

```typescript
const transport = createConnectTransport({
  baseUrl: "https://bmc.local:8443/api",
  headers: {
    Authorization: `Bearer ${token}`,
  },
});
```

### Transport Security

- **TLS 1.3 minimum**
- **HSTS headers** enforced
- **Self-signed certificates** for development
- **Let's Encrypt** support for production

## Error Handling

ConnectRPC uses structured error codes:

### Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `OK` | 200 | Success |
| `CANCELED` | 499 | Request canceled |
| `UNKNOWN` | 500 | Unknown error |
| `INVALID_ARGUMENT` | 400 | Invalid request |
| `DEADLINE_EXCEEDED` | 504 | Timeout |
| `NOT_FOUND` | 404 | Resource not found |
| `ALREADY_EXISTS` | 409 | Resource exists |
| `PERMISSION_DENIED` | 403 | Access denied |
| `UNAUTHENTICATED` | 401 | Not authenticated |
| `RESOURCE_EXHAUSTED` | 429 | Rate limited |
| `FAILED_PRECONDITION` | 412 | Precondition failed |
| `ABORTED` | 409 | Operation aborted |
| `OUT_OF_RANGE` | 400 | Value out of range |
| `UNIMPLEMENTED` | 501 | Not implemented |
| `INTERNAL` | 500 | Internal error |
| `UNAVAILABLE` | 503 | Service unavailable |
| `DATA_LOSS` | 500 | Data loss |

### Go Error Handling

```go
// Server responds with error
if invalid {
    return nil, connect.NewError(connect.CodeInvalidArgument,
        fmt.Errorf("invalid host ID: %s", id))
}

// Client handles error
resp, err := client.PowerOn(ctx, req)
if err != nil {
    code := connect.CodeOf(err)
    switch code {
    case connect.CodeNotFound:
        fmt.Println("Host not found")
    case connect.CodeInvalidArgument:
        fmt.Println("Invalid request:", err)
    default:
        fmt.Println("Unexpected error:", err)
    }
}
```

### TypeScript Error Handling

```typescript
import { ConnectError } from "@connectrpc/connect";

try {
  const response = await client.powerOn({ target: "host" });
} catch (err) {
  if (err instanceof ConnectError) {
    switch (err.code) {
      case Code.NotFound:
        console.log("Host not found");
        break;
      case Code.InvalidArgument:
        console.log("Invalid request:", err.message);
        break;
      default:
        console.log("Unexpected error:", err.message);
    }
  }
}
```

## IPC Communication (Internal)

Services communicate internally via NATS.

### Request/Reply Pattern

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

### Pub/Sub Pattern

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

### Subject Patterns

**Request/Reply**:
```
statemgr.host.{id}.state       -> Get state
statemgr.host.{id}.control     -> Change state
powermgr.host.{id}.action      -> Execute power action
sensormon.sensors.{id}.reading -> Get sensor reading
```

**Pub/Sub**:
```
statemgr.events.state_changed  -> State change events
sensormon.events.threshold     -> Threshold exceeded events
thermalmgr.events.zone         -> Thermal zone events
```

## Streaming Support

ConnectRPC supports server streaming, client streaming, and bidirectional streaming.

### Server Streaming Example

```protobuf
service SensorService {
  // Stream sensor readings
  rpc StreamReadings(StreamReadingsRequest) returns (stream SensorReading) {}
}
```

```typescript
// TypeScript client
for await (const reading of client.streamReadings({ sensorId: "cpu_temp" })) {
  console.log(`${reading.name}: ${reading.value}${reading.unit}`);
}
```

## API Versioning

- **Current**: `v1alpha1` (unstable API, may change)
- **Future**: `v1beta1` → `v1` (stable API)
- **Backward compatibility**: Maintained within major versions
- **Deprecation policy**: See `VERSIONING.md`

## WebUI Integration

The Web UI (`webui/`) consumes the public API via ConnectRPC:

- Type-safe clients generated from protobuf
- Automatic request/response validation
- Integrated error handling
- Real-time updates via streaming

## See Also

- @docs/llm-context/protobuf.md - Protobuf schema and code generation
- @docs/api.md - Detailed API documentation
- @docs/architecture.md - System architecture
