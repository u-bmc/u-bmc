# Hardware Integration

Reference this file with: `@docs/llm-context/hardware.md`

This document covers hardware abstraction layers and integration patterns for GPIO, I2C, HWMON, and other hardware interfaces.

## Hardware Abstraction Packages

| Package | Purpose |
|---------|---------|
| **gpio** | GPIO character device (gpiocdev) wrapper for power/reset/LED control |
| **i2c** | I2C/I3C/SMBus/PMBus protocol implementation for sensors, PSUs |
| **hwmon** | Linux hwmon subsystem access for sensor monitoring |
| **thermal** | PID control and thermal zone helpers |
| **kvm**, **usb** | Hardware-specific interfaces (partial/planned) |

## GPIO Integration

Use `pkg/gpio` for all GPIO operations (power control, reset, LEDs).

### Simple GPIO Operations

```go
// Read power-good status
isOn, err := gpio.GetGPIO("/dev/gpiochip0", "power-good-0")

// Toggle power button (200ms press)
err := gpio.ToggleGPIO("/dev/gpiochip0", "power-button-0", 200*time.Millisecond)

// Set LED on
err := gpio.SetGPIO("/dev/gpiochip0", "status-led-0", 1)
```

### Reusable Callbacks for State Machines

```go
// Create callback for power button toggle
powerOn := gpio.CreateToggleCallback(
    "/dev/gpiochip0", "power-button",
    200*time.Millisecond,
    gpio.AsOutput(),
)

// Use in state machine
sm.Configure("off", "on", powerOn)
```

### Direct Library Access

```go
// Get direct access for complex operations
line, err := gpio.RequestLine(
    "/dev/gpiochip0", "power-button-0",
    gpio.AsOutput(),
    gpio.WithActiveLow(),
)
defer line.Close()

// Read/write values
err = line.SetValue(1)
value, err := line.Value()

// Edge detection for monitoring
line, err := gpio.RequestLine(
    "/dev/gpiochip0", "complex-gpio",
    gpio.AsInput(),
    gpio.WithEdgeDetection(gpio.EdgeBoth),
)
```

### GPIO Line Naming

Prefer functional names from device tree:

```go
// ✅ GOOD - functional names
"power-button-0"
"reset-button-0"
"power-good-0"
"status-led-0"

// ❌ AVOID - numeric pins
"GPIOA7"
"GPIO_45"
```

### GPIO Troubleshooting

```bash
# Verify GPIO chip exists
ls -la /dev/gpiochip*

# Check line names
gpioinfo /dev/gpiochip0

# Verify permissions (may need root)
# Verify active state (high/low) matches hardware
```

## I2C Integration

Use `pkg/i2c` for sensor and power management IC communication.

### I2C Configuration

```go
cfg := i2c.NewConfig(
    i2c.WithBus(1),
    i2c.WithAddress(0x58),  // PSU at 0x58
    i2c.WithProtocol(i2c.ProtocolPMBus),
)

conn, err := i2c.Open(cfg)
if err != nil {
    return err
}
defer conn.Close()

// Read voltage using PMBus
data, err := conn.Read(2)
```

### I2C Protocols

- **I2C**: Basic I2C transactions
- **SMBus**: System Management Bus (common for sensors)
- **PMBus**: Power Management Bus (PSUs, voltage regulators)
- **I3C**: Improved I2C (future support)

### I2C Troubleshooting

```bash
# List I2C buses
i2cdetect -l

# Scan bus for devices
i2cdetect -y 1

# Read register (requires i2c-tools)
i2cget -y 1 0x58 0x8b w

# Check permissions
ls -la /dev/i2c-*
```

## HWMON Integration

Use `pkg/hwmon` for accessing Linux hwmon sensors.

### Reading Sensors

```go
// Find device by name
devicePath, err := hwmon.FindDeviceByName("coretemp")
// devicePath: "/sys/class/hwmon/hwmon0"

// Read temperature (millidegrees Celsius)
value, err := hwmon.ReadInt(filepath.Join(devicePath, "temp1_input"))
tempC := float64(value) / 1000.0

// Read label
label, err := hwmon.ReadString(filepath.Join(devicePath, "temp1_label"))
```

### Fan Control

```go
// Set fan PWM (0-255)
err := hwmon.WriteInt("/sys/class/hwmon/hwmon1/pwm1", 128) // 50%

// Read current fan speed (RPM)
rpm, err := hwmon.ReadInt("/sys/class/hwmon/hwmon1/fan1_input")
```

### HWMON Troubleshooting

```bash
# List hwmon devices
ls -la /sys/class/hwmon/

# Check device name
cat /sys/class/hwmon/hwmon0/name

# List available sensors
ls /sys/class/hwmon/hwmon0/

# Read temperature
cat /sys/class/hwmon/hwmon0/temp1_input

# Check permissions
ls -la /sys/class/hwmon/hwmon0/
```

## Thermal Control

Thermal management combines sensor data with PID-based fan control.

### PID Control Flow

```
1. sensormon reads temperatures from HWMON/I2C
   ↓
2. thermalmgr aggregates sensor data by thermal zone
   ↓
3. PID algorithm calculates fan speed based on target vs. current temp
   ↓
4. Fan speed written back via HWMON PWM device
```

### PID Tuning Parameters

```go
PIDProfile: thermalmgr.PIDProfile{
    Kp: 50.0,      // Proportional gain (immediate response)
    Ki: 2.0,       // Integral gain (eliminate steady-state error)
    Kd: 100.0,     // Derivative gain (dampen oscillation)
    SampleTime: 5 * time.Second,
    MinOutput: 20,  // 20% minimum fan speed
    MaxOutput: 100, // 100% maximum fan speed
}
```

**Tuning Guidelines**:
- **Kp**: Start with moderate value, increase for faster response
- **Ki**: Low value to prevent integral windup, increase to eliminate offset
- **Kd**: High value to reduce overshoot and oscillation
- **SampleTime**: Match sensor polling rate (typically 1-10 seconds)

### Thermal Zone Example

```go
thermalmgr.WithZones([]thermalmgr.ThermalZoneConfig{
    {
        Name: "cpu_zone",
        Sensors: []string{"cpu_temp", "cpu_package_temp"},
        CoolingDevices: []string{"fan.0", "fan.1"},
        TargetTemp: 70.0,
        PIDProfile: thermalmgr.PIDProfile{ /* ... */ },
    },
    {
        Name: "system_zone",
        Sensors: []string{"ambient_temp", "pch_temp"},
        CoolingDevices: []string{"fan.2"},
        TargetTemp: 45.0,
        PIDProfile: thermalmgr.PIDProfile{ /* ... */ },
    },
})
```

## State Machine Pattern

Use `pkg/state` for component state machines with hardware callbacks.

```go
// Create a power state machine
sm, err := state.NewStateMachine(
    state.WithName("host-0-power"),
    state.WithInitialState("off"),
    state.WithStates("off", "on", "transitioning"),
    state.WithTransition("off", "on", "power_on"),
    state.WithTransition("on", "off", "power_off"),
    state.WithPersistence(func(name, state string) error {
        return saveToDatabase(name, state)
    }),
)

// Fire transitions (triggers callbacks)
if err := sm.Fire(ctx, "power_on"); err != nil {
    log.Printf("Transition failed: %v", err)
}

// Check current state (thread-safe)
currentState := sm.State()
```

## Hardware Prerequisites

### Linux Kernel Requirements

- **GPIO character device support**: `CONFIG_GPIO_CDEV`
- **I2C support**: `CONFIG_I2C` + relevant drivers
- **HWMON drivers**: Platform-specific sensor drivers
- **PWM support**: `CONFIG_PWM` for fan control

### Build Requirements

- **Go 1.24.0+**
- **Linux target**: Cross-compilation for ARM/x86_64
- **Build tags**: May need platform-specific build tags

### Example Build Command

```bash
GOOS=linux GOARCH=arm GOARM=7,softfloat go build -ldflags="-s -w" -o iec
```

## Platform-Specific Configuration

Each hardware platform configures GPIO lines, I2C buses, and sensors in its entrypoint:

```
targets/mainboards/asus/iec/
├── main.go          # Platform entrypoint
├── config.go        # Helper functions for sensor/power/thermal setup
└── README.md        # Platform-specific notes
```

### Configuration Helpers

```go
// config.go
func createPowerConfig() []powermgr.Option {
    return []powermgr.Option{
        powermgr.WithGPIOChip("/dev/gpiochip0"),
        powermgr.WithComponents(map[string]powermgr.ComponentConfig{
            "host.0": {
                GPIO: powermgr.GPIOConfig{
                    PowerButton: /* ... */,
                    ResetButton: /* ... */,
                    PowerStatus: /* ... */,
                },
            },
        }),
    }
}

func createSensorConfig() []sensormon.Option {
    return []sensormon.Option{
        sensormon.WithSensors([]sensormon.SensorDefinition{
            /* ... sensor definitions ... */
        }),
    }
}
```

## Debugging Hardware Issues

### Common Issues

**GPIO errors**:
- Verify chip exists: `/dev/gpiochip*`
- Check line names match device tree
- Verify active state (high/low)
- Check file permissions

**I2C errors**:
- Verify bus exists: `/dev/i2c-*`
- Check device address with `i2cdetect`
- Verify correct protocol (I2C, SMBus, PMBus)
- Check for address conflicts

**HWMON errors**:
- Verify device path: `/sys/class/hwmon/`
- Check kernel module loaded
- Verify sensor file exists (`temp1_input`, etc.)
- Check read/write permissions

**Thermal control issues**:
- Verify PWM device is writable
- Check PID parameters (may need tuning)
- Monitor sensor values and fan response
- Check for thermal runaway or oscillation

## See Also

- @docs/llm-context/services.md - Service integration details
- @docs/gpio.md - Detailed GPIO package documentation
- @docs/sensormon.md - Sensor monitoring setup
- @docs/thermalmgr.md - Thermal zones and PID tuning
- @docs/porting.md - Adding new hardware platforms
