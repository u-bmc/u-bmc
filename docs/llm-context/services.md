# BMC Services Architecture

Reference this file with: `@docs/llm-context/services.md`

This document covers the service-oriented architecture and individual service implementations in u-bmc.

## Service Overview

Each service is a standalone component implementing the `Service` interface with focused responsibilities.

| Service | Responsibility | Triggers | Listens |
|---------|-----------------|----------|---------|
| **operator** | Service orchestration, supervision, lifecycle | Startup signal | All services |
| **ipc** | Embedded NATS server, connection management | Operator | All services |
| **statemgr** | State machines for hosts, chassis, BMC | API requests (websrv) | powermgr, ledmgr |
| **powermgr** | Physical power operations via GPIO/I2C | statemgr | GPIO, I2C hardware |
| **thermalmgr** | Fan control, PID profiles, thermal protection | sensormon (temp data) | hwmon, PWM devices |
| **sensormon** | Sensor discovery, polling, thresholds | Timer loop | HWMON, I2C, PMBus |
| **ledmgr** | Status/power/identify LED control | statemgr, thermalmgr | GPIO hardware |
| **websrv** | HTTPS entry point, ConnectRPC/REST API | TLS client requests | statemgr, powermgr, etc. |
| **inventorymgr** | Asset and component metadata | Startup | EEPROM, configuration |
| **usermgr** | User accounts and authentication | websrv | Local storage |
| **securitymgr** | Authorization and security policy | websrv | Local storage |
| **updatemgr** | Firmware/software update coordination | websrv | Storage, update systems |
| **telemetry** | Metrics and distributed tracing | All services | OpenTelemetry exporters |
| **ipmisrv** | IPMI compatibility (work in progress) | IPMI clients | IPC, services |
| **kvmsrv** | KVM/remote video + HID (planned) | KVM clients | GPU, input devices |
| **consolesrv** | Serial-over-LAN (planned) | SOL clients | Serial devices |

## Service File Structure

```
service/powermgr/
├── doc.go           # Package documentation
├── service.go       # Main service implementation
├── options.go       # Configuration options
├── host.go          # Host power operations
├── chassis.go       # Chassis power operations
├── bmc.go           # BMC power operations
└── *_test.go        # Test files (if any)
```

## Core Services

### operator - Service Orchestrator

**Responsibility**: Start, supervise, and coordinate all services.

**Key Features**:
- Service lifecycle management
- Automatic restart on failure (transient policy)
- Graceful shutdown coordination
- Mount point setup
- OpenTelemetry initialization
- Logging coordination

**Startup Order**:
1. IPC service (communication infrastructure)
2. Core services in parallel (statemgr, powermgr, thermalmgr, sensormon)
3. Management services (ledmgr, inventorymgr, usermgr, securitymgr, updatemgr)
4. Protocol services (websrv, ipmisrv, kvmsrv, consolesrv)
5. Telemetry service

**Supervision Strategy**:
- Services are restarted automatically if they return an error
- Transient failures trigger restart with backoff
- Fatal errors trigger graceful system shutdown
- Service dependencies are respected during shutdown

### statemgr - State Management Service

**Responsibility**: Manages component state machines and coordinates transitions.

**Key Features**:
- Finite state machines for hosts, chassis, BMC
- State persistence to JetStream
- Event broadcasting on state changes
- Coordination with powermgr and ledmgr

**API Subject Pattern**:
```
statemgr.host.{id}.state       -> GetHostResponse
statemgr.host.{id}.control     -> ChangeHostStateRequest/Response
statemgr.chassis.{id}.state    -> GetChassisResponse
statemgr.bmc.{id}.state        -> GetManagementControllerResponse
```

**State Machine States**:
- **Host**: OFF → TRANSITIONING → ON (with ERROR, QUIESCED, DIAGNOSTIC)
- **Chassis**: OFF → ON (with WARNING, CRITICAL, FAILED)
- **BMC**: NOT_READY → READY (with DISABLED, ERROR, QUIESCED, DIAGNOSTIC)

**Integration**:
- Receives power action requests from API (via websrv)
- Sends execution requests to powermgr
- Requests LED updates to ledmgr
- Broadcasts state change events

### powermgr - Power Management Service

**Responsibility**: Executes physical power operations.

**Key Features**:
- GPIO-based power control (default)
- I2C backend support
- Power button timing (soft vs. hard power-off)
- Power good monitoring

**Backends**:
- **GPIO**: Direct hardware control via gpio-cdev
- **I2C**: Control via I2C power management ICs
- **Custom**: Platform-specific implementations

**API Subject Pattern**:
```
powermgr.host.{id}.action          -> ChangeHostStateRequest
powermgr.chassis.{id}.action       -> ChangeChassisStateRequest
powermgr.bmc.{id}.action           -> ChangeManagementControllerStateRequest
```

**Power Operations**:
- **Power On**: 200ms momentary press (soft power button)
- **Power Off**: 200ms momentary press (initiates graceful shutdown)
- **Force Off**: 4+ second hold (hard power-off)
- **Reset**: 100ms momentary press (reset button)

**Configuration Example**:
```go
powermgr := powermgr.New(
    powermgr.WithGPIOChip("/dev/gpiochip0"),
    powermgr.WithHostManagement(true),
    powermgr.WithComponents(map[string]powermgr.ComponentConfig{
        "host.0": {
            GPIO: powermgr.GPIOConfig{
                PowerButton: powermgr.GPIOLineConfig{
                    Line: "power-button-0",
                    ActiveState: gpio.ActiveLow,
                },
                ResetButton: powermgr.GPIOLineConfig{
                    Line: "reset-button-0",
                    ActiveState: gpio.ActiveLow,
                },
                PowerStatus: powermgr.GPIOLineConfig{
                    Line: "power-good-0",
                    ActiveState: gpio.ActiveHigh,
                },
            },
        },
    }),
)
```

### thermalmgr - Thermal Management Service

**Responsibility**: Fan control and thermal protection.

**Key Features**:
- PID-based fan control
- Thermal zones and sensor grouping
- Temperature thresholds (warning, critical)
- Cooling device management

**Thermal Zones**:
- Group sensors by location (CPU zone, system zone, PSU zone)
- Each zone has target temperature and associated cooling devices
- PID profile defines control parameters (Kp, Ki, Kd, sample time)

**Configuration Example**:
```go
thermalmgr := thermalmgr.New(
    thermalmgr.WithZones([]thermalmgr.ThermalZoneConfig{
        {
            Name: "cpu_zone",
            Sensors: []string{"cpu_temp", "cpu_package_temp"},
            CoolingDevices: []string{"fan.0", "fan.1"},
            TargetTemp: 70.0,
            PIDProfile: thermalmgr.PIDProfile{
                Kp: 50.0,      // Proportional gain
                Ki: 2.0,       // Integral gain
                Kd: 100.0,     // Derivative gain
                SampleTime: 5 * time.Second,
                MinOutput: 20,  // 20% minimum fan speed
                MaxOutput: 100, // 100% maximum fan speed
            },
        },
    }),
)
```

**Example Flow**:
```
CPU Temperature: 72°C (from sensormon)
  ↓
Thermal Zone (CPU): groups CPU + package temps
  ↓
PID Algorithm:
  - Target: 70°C
  - Error: 72 - 70 = 2°C
  - Output: 2 * Kp + integral + derivative
  ↓
Fan Speed: 60% (written to /sys/class/hwmon/hwmon1/pwm1)
```

### sensormon - Sensor Monitoring Service

**Responsibility**: Sensor discovery, polling, and threshold detection.

**Key Features**:
- HWMON integration for reading sensors
- I2C/PMBus device support
- Configurable polling intervals
- Threshold event generation

**Sensor Backends**:
- **hwmon**: Linux hwmon subsystem (`/sys/class/hwmon/`)
- **I2C**: Direct I2C/SMBus device reads
- **PMBus**: Power management bus protocol

**Configuration Example**:
```go
sensormon := sensormon.New(
    sensormon.WithSensors([]sensormon.SensorDefinition{
        {
            ID: "cpu_temp",
            Name: "CPU Temperature",
            Context: v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
            Unit: v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
            Backend: sensormon.BackendTypeHwmon,
            UpperThresholds: &sensormon.Threshold{
                Warning: ptrFloat64(75.0),
                Critical: ptrFloat64(85.0),
            },
            HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
                "coretemp",
                "temp1_input",
                "temp1_input", "temp1_label",
            ),
        },
    }),
)
```

### ledmgr - LED Management Service

**Responsibility**: Control system status, power, and identify LEDs.

**Key Features**:
- GPIO-based LED control
- LED state mapping (on, off, blinking)
- Integration with statemgr and thermalmgr

**LED Types**:
- **Power LED**: ON when host powered, OFF when powered off
- **Status/Health LED**: ON/blink on warning, fast-blink on critical
- **Identify LED**: ON during identification request

**Configuration**:
```go
ledmgr := ledmgr.New(
    ledmgr.WithGPIOChip("/dev/gpiochip0"),
    ledmgr.WithLEDs([]ledmgr.LEDConfig{
        {
            Name: "power-led",
            Type: v1alpha1.LED_TYPE_POWER,
            GPIO: ledmgr.GPIOLineConfig{
                Line: "power-led-0",
                ActiveState: gpio.ActiveHigh,
            },
        },
    }),
)
```

### websrv - Web Server Service

**Responsibility**: HTTPS entry point, API serving, TLS termination.

**Key Features**:
- HTTP/3 (QUIC) support
- HTTP/2 and HTTP/1.1 fallback
- ConnectRPC API serving
- REST transcoding via protobuf
- Optional static web UI serving
- Automatic certificate management

**Protocol Support**:
```
HTTP/3 (QUIC) - Primary
  ↓ (fallback)
HTTP/2 (TLS)
  ↓ (fallback)
HTTP/1.1 (TLS/redirect)
```

**Configuration Example**:
```go
websrv := websrv.New(
    websrv.WithAddr(":8443"),
    websrv.WithCertificateType(cert.CertificateTypeSelfSigned),
    websrv.WithHostname("bmc.local"),
    websrv.WithWebUI(true),
    websrv.WithWebUIPath("/var/www/bmc-ui"),
    websrv.WithReadTimeout(15*time.Second),
    websrv.WithWriteTimeout(15*time.Second),
)
```

## Platform Entrypoint Pattern

Each target configures services via functional options:

```go
func main() {
    op := operator.New(
        operator.WithServiceName("vendor-board-operator"),
        operator.WithStatemgr(createStateConfig()...),
        operator.WithPowermgr(createPowerConfig()...),
        operator.WithSensormon(createSensorConfig()...),
        operator.WithThermalmgr(createThermalConfig()...),
        // ... other services
    )
    if err := op.Run(context.Background(), nil); err != nil {
        panic(err)
    }
}
```

## See Also

- @docs/llm-context/go-patterns.md - Service implementation patterns
- @docs/llm-context/hardware.md - Hardware integration details
- @docs/architecture.md - Service dependency graph
