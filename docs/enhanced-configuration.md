# Enhanced Configuration System for u-BMC Services

This document describes the enhanced configuration system for u-BMC services, focusing on user-defined sensor configurations, power management callbacks, thermal control zones, and mock backends for testing.

## Overview

The u-BMC enhanced configuration system provides:

- **User-defined sensor configurations** with detailed specifications
- **Event-driven callbacks** for custom hardware integration
- **Mock backends** for testing and development
- **Comprehensive thermal zones** with PID control
- **Flexible power management** with multiple backend types

This system allows for fine-grained control over hardware monitoring and management while providing comprehensive testing capabilities.

## Sensor Configuration

### Basic Sensor Definition

```go
sensor := sensormon.SensorDefinition{
    ID:          "cpu_temp",
    Name:        "CPU Temperature",
    Description: "Main CPU die temperature",
    Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
    Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
    Backend:     sensormon.BackendTypeHwmon,
    Enabled:     true,
}
```

### Hardware Sensor Configuration

For real hardware sensors using hwmon:

```go
sensor := sensormon.SensorDefinition{
    ID:      "motherboard_temp",
    Name:    "Motherboard Temperature",
    Context: v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
    Unit:    v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
    Backend: sensormon.BackendTypeHwmon,
    Location: sensormon.Location{
        Zone:      "system",
        Position:  "center",
        Component: "Motherboard",
        Coordinates: map[string]string{
            "area": "vrm_section",
        },
    },
    UpperThresholds: &sensormon.Threshold{
        Warning:  &[]float64{65.0}[0],
        Critical: &[]float64{75.0}[0],
    },
    HwmonConfig: &sensormon.HwmonSensorConfig{
        MatchPattern:  "nct6775|it87",  // Match multiple chip types
        AttributeName: "temp1_input",
        LabelAttribute: "temp1_label",
        ScaleFactor:   1000,            // Convert millidegrees to degrees
        RequiredFiles: []string{"temp1_input", "temp1_label"},
    },
    Enabled: true,
}
```

### GPIO Sensor Configuration

For discrete sensors using GPIO:

```go
sensor := sensormon.SensorDefinition{
    ID:      "power_good",
    Name:    "Power Good Signal",
    Context: v1alpha1.SensorContext_SENSOR_CONTEXT_VOLTAGE,
    Backend: sensormon.BackendTypeGPIO,
    GPIOConfig: &sensormon.GPIOSensorConfig{
        ChipPath:     "/dev/gpiochip0",
        Line:         25,
        ActiveState:  "high",
        PullResistor: "up",
        DebounceTime: 10 * time.Millisecond,
        ValueMapping: map[string]string{
            "0": "power_fail",
            "1": "power_good",
        },
    },
    Enabled: true,
}
```

### Mock Sensor Configuration

For testing and development:

```go
// Fixed value mock sensor
fixedSensor := sensormon.SensorDefinition{
    ID:      "test_temp",
    Name:    "Test Temperature",
    Context: v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
    Unit:    v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
    Backend: sensormon.BackendTypeMock,
    MockConfig: &sensormon.MockSensorConfig{
        Behavior:  sensormon.MockBehaviorFixed,
        BaseValue: 42.0,
    },
    Enabled: true,
}

// Dynamic mock sensor with sine wave pattern
dynamicSensor := sensormon.SensorDefinition{
    ID:      "dynamic_fan",
    Name:    "Dynamic Fan Speed",
    Context: v1alpha1.SensorContext_SENSOR_CONTEXT_TACH,
    Unit:    v1alpha1.SensorUnit_SENSOR_UNIT_RPM,
    Backend: sensormon.BackendTypeMock,
    MockConfig: &sensormon.MockSensorConfig{
        Behavior:  sensormon.MockBehaviorSine,
        BaseValue: 1200.0,
        Variance:  300.0,
        Period:    60 * time.Second,
        MinValue:  800.0,
        MaxValue:  1800.0,
    },
    Enabled: true,
}

// Mock sensor with simulated failures
unreliableSensor := sensormon.SensorDefinition{
    ID:      "unreliable_sensor",
    Name:    "Unreliable Test Sensor",
    Context: v1alpha1.SensorContext_SENSOR_CONTEXT_VOLTAGE,
    Backend: sensormon.BackendTypeMock,
    MockConfig: &sensormon.MockSensorConfig{
        Behavior:    sensormon.MockBehaviorRandomize,
        BaseValue:   3.3,
        Variance:    0.1,
        FailureRate: 0.05, // 5% failure rate
    },
    Enabled: true,
}
```

### Sensor Event Callbacks

Configure custom callbacks for sensor events:

```go
callbacks := sensormon.SensorCallbacks{
    OnSensorRead: func(sensorID string, event sensormon.SensorEvent, data interface{}) error {
        // Log all sensor reads
        log.Printf("Sensor %s read: %v", sensorID, data)
        return nil
    },
    
    OnThresholdWarning: func(sensorID string, event sensormon.SensorEvent, data interface{}) error {
        // Handle warning thresholds
        log.Printf("WARNING: Sensor %s exceeded warning threshold", sensorID)
        
        // Trigger fan speed increase
        if strings.Contains(sensorID, "temp") {
            return increaseFanSpeed(sensorID, 10) // Increase by 10%
        }
        return nil
    },
    
    OnThresholdCritical: func(sensorID string, event sensormon.SensorEvent, data interface{}) error {
        // Handle critical thresholds
        log.Printf("CRITICAL: Sensor %s exceeded critical threshold", sensorID)
        
        // Trigger emergency cooling
        if strings.Contains(sensorID, "temp") {
            return triggerEmergencyCooling()
        }
        
        // Trigger emergency shutdown for severe conditions
        if strings.Contains(sensorID, "cpu") {
            return triggerEmergencyShutdown()
        }
        return nil
    },
    
    OnSensorError: func(sensorID string, event sensormon.SensorEvent, data interface{}) error {
        // Handle sensor communication errors
        log.Printf("ERROR: Sensor %s communication failed: %v", sensorID, data)
        
        // Mark sensor as degraded and switch to backup
        return switchToBackupSensor(sensorID)
    },
    
    OnSensorDiscovered: func(sensorID string, event sensormon.SensorEvent, data interface{}) error {
        // Handle newly discovered sensors
        log.Printf("INFO: New sensor discovered: %s", sensorID)
        return configureDynamicSensor(sensorID)
    },
}
```

## Power Management Configuration

### GPIO-Based Power Control

```go
// Define power components with GPIO control
hostComponent := powermgr.ComponentConfig{
    Name:    "Main Host System",
    Type:    "host",
    Enabled: true,
    Backend: powermgr.BackendTypeGPIO,
    GPIO:    powermgr.NewGPIOConfig(18, 19, 20), // Power, Reset, Status GPIO pins
    OperationTimeout: 30 * time.Second,
    PowerOnDelay:     3 * time.Second,
    PowerOffDelay:    10 * time.Second,
    ResetDelay:       1 * time.Second,
    ForceOffDelay:    15 * time.Second,
}
```

### I2C-Based Power Control

```go
// Define power components with I2C control
psuComponent := powermgr.ComponentConfig{
    Name:    "Power Supply Unit",
    Type:    "psu",
    Enabled: true,
    Backend: powermgr.BackendTypeI2C,
    I2C:     powermgr.NewI2CConfig("/dev/i2c-1", 0x48),
    OperationTimeout: 15 * time.Second,
    PowerOnDelay:     2 * time.Second,
    PowerOffDelay:    5 * time.Second,
}
```

### Mock Power Control

```go
// Define mock power components for testing
mockComponent := powermgr.ComponentConfig{
    Name:    "Test Host",
    Type:    "host",
    Enabled: true,
    Backend: powermgr.BackendTypeMock,
    Mock:    powermgr.NewReliableMockConfig(false), // Start powered off
    OperationTimeout: 5 * time.Second,
    PowerOnDelay:     1 * time.Second,
    PowerOffDelay:    2 * time.Second,
}

// Mock with simulated failures
unreliableMockComponent := powermgr.ComponentConfig{
    Name:    "Unreliable Test Component",
    Type:    "test",
    Enabled: true,
    Backend: powermgr.BackendTypeMock,
    Mock:    powermgr.NewMockConfigWithFailures(0.1, true), // 10% failure rate
}
```

### Power Event Callbacks

```go
powerCallbacks := powermgr.PowerCallbacks{
    OnPowerOn: func(componentName string, event powermgr.PowerEvent, data interface{}) error {
        log.Printf("Component %s powered on", componentName)
        
        // Update LED status
        return updateLEDStatus(componentName, "on")
    },
    
    OnPowerOff: func(componentName string, event powermgr.PowerEvent, data interface{}) error {
        log.Printf("Component %s powered off", componentName)
        
        // Update LED status
        return updateLEDStatus(componentName, "off")
    },
    
    OnEmergencyShutdown: func(componentName string, event powermgr.PowerEvent, data interface{}) error {
        log.Printf("EMERGENCY: Shutting down %s due to thermal emergency", componentName)
        
        // Send alert and log emergency
        sendEmergencyAlert(componentName, data)
        return logEmergencyShutdown(componentName, data)
    },
    
    OnThermalThrottling: func(componentName string, event powermgr.PowerEvent, data interface{}) error {
        log.Printf("Thermal throttling activated for %s", componentName)
        
        // Reduce performance to decrease heat generation
        return reducePerformance(componentName, 20) // Reduce by 20%
    },
}
```

## Thermal Management Configuration

### Cooling Device Configuration

```go
// Real fan control
fanControl := thermalmgr.CoolingDeviceConfig{
    ID:               "cpu_fan_1",
    Name:             "CPU Fan 1",
    Type:             thermalmgr.CoolingDeviceTypeFan,
    Enabled:          true,
    MinSpeed:         20.0,  // 20% minimum speed
    MaxSpeed:         100.0, // 100% maximum speed
    InitialSpeed:     30.0,  // 30% initial speed
    HwmonPath:        "/sys/class/hwmon/hwmon1",
    PWMChannel:       1,
    CustomAttributes: map[string]string{
        "location": "cpu_socket_1",
        "type":     "axial_fan",
    },
}

// Mock cooling device for testing
mockFan := thermalmgr.CoolingDeviceConfig{
    ID:           "mock_fan_1",
    Name:         "Mock Fan 1",
    Type:         thermalmgr.CoolingDeviceTypeMock,
    Enabled:      true,
    MinSpeed:     0.0,
    MaxSpeed:     100.0,
    InitialSpeed: 25.0,
}
```

### Thermal Zone Configuration

```go
// CPU thermal zone with PID control
cpuZone := thermalmgr.ThermalZoneConfig{
    ID:               "cpu_thermal_zone",
    Name:             "CPU Thermal Zone",
    Description:      "Primary CPU thermal management",
    Enabled:          true,
    SensorIDs:        []string{"cpu_temp", "cpu_vrm_temp"},
    CoolingDeviceIDs: []string{"cpu_fan_1", "cpu_fan_2"},
    TargetTemp:       65.0,  // Target temperature in Celsius
    WarningTemp:      75.0,  // Warning threshold
    CriticalTemp:     85.0,  // Critical threshold
    EmergencyTemp:    95.0,  // Emergency shutdown threshold
    PIDConfig: &thermalmgr.PIDConfig{
        Kp:         1.5,              // Proportional gain
        Ki:         0.15,             // Integral gain
        Kd:         0.1,              // Derivative gain
        SampleTime: 2 * time.Second,  // Control loop sample time
        OutputMin:  20.0,             // Minimum fan speed (%)
        OutputMax:  100.0,            // Maximum fan speed (%)
    },
    CustomAttributes: map[string]string{
        "priority":    "high",
        "cooling_type": "active",
    },
}

// System ambient thermal zone
systemZone := thermalmgr.ThermalZoneConfig{
    ID:               "system_thermal_zone",
    Name:             "System Ambient Zone",
    Description:      "General system thermal management",
    Enabled:          true,
    SensorIDs:        []string{"sys_temp_1", "sys_temp_2"},
    CoolingDeviceIDs: []string{"case_fan_1", "case_fan_2"},
    TargetTemp:       40.0,
    WarningTemp:      45.0,
    CriticalTemp:     55.0,
    PIDConfig: &thermalmgr.PIDConfig{
        Kp:         1.0,
        Ki:         0.08,
        Kd:         0.02,
        SampleTime: 5 * time.Second, // Slower response for ambient
        OutputMin:  10.0,
        OutputMax:  80.0,             // Don't run case fans at 100%
    },
}
```

### Thermal Event Callbacks

```go
thermalCallbacks := thermalmgr.ThermalCallbacks{
    OnTemperatureWarning: func(zoneName string, event thermalmgr.ThermalEvent, data interface{}) error {
        log.Printf("Thermal warning in zone %s", zoneName)
        
        // Increase fan speeds in the zone
        return increaseCoolingForZone(zoneName, 15) // Increase by 15%
    },
    
    OnTemperatureCritical: func(zoneName string, event thermalmgr.ThermalEvent, data interface{}) error {
        log.Printf("CRITICAL: Thermal emergency in zone %s", zoneName)
        
        // Maximum cooling for the zone
        err := setMaximumCoolingForZone(zoneName)
        if err != nil {
            return err
        }
        
        // If CPU zone, consider throttling
        if zoneName == "cpu_thermal_zone" {
            return requestCPUThrottling(25) // 25% throttling
        }
        
        return nil
    },
    
    OnEmergencyShutdown: func(zoneName string, event thermalmgr.ThermalEvent, data interface{}) error {
        log.Printf("EMERGENCY: Initiating thermal shutdown for zone %s", zoneName)
        
        // Send emergency alert
        sendThermalEmergencyAlert(zoneName, data)
        
        // Initiate emergency shutdown sequence
        return initiateEmergencyShutdown("thermal_emergency", zoneName)
    },
    
    OnCoolingEngaged: func(zoneName string, event thermalmgr.ThermalEvent, data interface{}) error {
        log.Printf("Cooling engaged for zone %s", zoneName)
        
        // Update system status indicators
        return updateCoolingStatus(zoneName, "active")
    },
    
    OnPIDControllerUpdated: func(zoneName string, event thermalmgr.ThermalEvent, data interface{}) error {
        // Log PID controller updates for tuning
        pidData := data.(map[string]interface{})
        log.Printf("PID update for zone %s: output=%.1f%%", zoneName, pidData["output"])
        
        return logPIDTuningData(zoneName, pidData)
    },
}
```

## Complete Configuration Examples

### Local Testing Configuration (All Mock)

```go
func createTestConfiguration() {
    // Mock sensors for testing
    sensors := []sensormon.SensorDefinition{
        {
            ID:      "mock_cpu_temp",
            Name:    "Mock CPU Temperature",
            Context: v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
            Unit:    v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
            Backend: sensormon.BackendTypeMock,
            MockConfig: sensormon.NewMockTemperatureSensor(45.0),
            UpperThresholds: &sensormon.Threshold{
                Warning:  &[]float64{70.0}[0],
                Critical: &[]float64{80.0}[0],
            },
            Enabled: true,
        },
        {
            ID:      "mock_fan",
            Name:    "Mock System Fan",
            Context: v1alpha1.SensorContext_SENSOR_CONTEXT_TACH,
            Unit:    v1alpha1.SensorUnit_SENSOR_UNIT_RPM,
            Backend: sensormon.BackendTypeMock,
            MockConfig: sensormon.NewMockFanSensor(1200.0),
            LowerThresholds: &sensormon.Threshold{
                Warning:  &[]float64{800.0}[0],
                Critical: &[]float64{500.0}[0],
            },
            Enabled: true,
        },
    }
    
    // Mock power components
    powerComponents := map[string]powermgr.ComponentConfig{
        "mock_host": {
            Name:    "Mock Host",
            Type:    "host",
            Enabled: true,
            Backend: powermgr.BackendTypeMock,
            Mock:    powermgr.NewReliableMockConfig(false),
        },
    }
    
    // Mock cooling devices
    coolingDevices := []thermalmgr.CoolingDeviceConfig{
        thermalmgr.NewMockCoolingDevice("mock_cpu_fan", "Mock CPU Fan", 20.0, 100.0, 30.0),
    }
    
    // Mock thermal zones
    thermalZones := []thermalmgr.ThermalZoneConfig{
        thermalmgr.NewThermalZone(
            "mock_cpu_zone",
            "Mock CPU Zone",
            []string{"mock_cpu_temp"},
            []string{"mock_cpu_fan"},
            60.0, 70.0, 80.0,
        ),
    }
    
    // Configure services
    sensorConfig := []sensormon.Option{
        sensormon.WithServiceName("mock-sensormon"),
        sensormon.WithMockSensors(true),
        sensormon.WithoutHwmonSensors(),
        sensormon.WithoutGPIOSensors(),
        sensormon.WithSensorDefinitions(sensors...),
        sensormon.WithMockFailureSimulation(false, 0.0),
    }
    
    powerConfig := []powermgr.Option{
        powermgr.WithServiceName("mock-powermgr"),
        powermgr.WithMockBackends(true),
        powermgr.WithComponents(powerComponents),
    }
    
    thermalConfig := []thermalmgr.Option{
        thermalmgr.WithServiceName("mock-thermalmgr"),
        thermalmgr.WithMockMode(true),
        thermalmgr.WithCoolingDevices(coolingDevices...),
        thermalmgr.WithThermalZones(thermalZones...),
    }
}
```

### Production Hardware Configuration

```go
func createProductionConfiguration() {
    // Real hardware sensors
    sensors := []sensormon.SensorDefinition{
        {
            ID:      "cpu_die_temp",
            Name:    "CPU Die Temperature",
            Context: v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
            Unit:    v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
            Backend: sensormon.BackendTypeHwmon,
            HwmonConfig: &sensormon.HwmonSensorConfig{
                MatchPattern:  "coretemp",
                AttributeName: "temp1_input",
                LabelAttribute: "temp1_label",
                ScaleFactor:   1000,
            },
            UpperThresholds: &sensormon.Threshold{
                Warning:  &[]float64{75.0}[0],
                Critical: &[]float64{85.0}[0],
            },
            Location: sensormon.Location{
                Zone:      "cpu",
                Position:  "die",
                Component: "CPU_MAIN",
            },
            Enabled: true,
        },
        {
            ID:      "system_fan_1",
            Name:    "System Fan 1",
            Context: v1alpha1.SensorContext_SENSOR_CONTEXT_TACH,
            Unit:    v1alpha1.SensorUnit_SENSOR_UNIT_RPM,
            Backend: sensormon.BackendTypeHwmon,
            HwmonConfig: &sensormon.HwmonSensorConfig{
                MatchPattern:  "nct6775",
                AttributeName: "fan1_input",
                LabelAttribute: "fan1_label",
            },
            LowerThresholds: &sensormon.Threshold{
                Warning:  &[]float64{800.0}[0],
                Critical: &[]float64{500.0}[0],
            },
            Location: sensormon.Location{
                Zone:     "cooling",
                Position: "front",
            },
            Enabled: true,
        },
    }
    
    // Real power components with GPIO
    powerComponents := map[string]powermgr.ComponentConfig{
        "main_host": {
            Name:    "Main Host System",
            Type:    "host",
            Enabled: true,
            Backend: powermgr.BackendTypeGPIO,
            GPIO:    powermgr.NewGPIOConfig(18, 19, 20),
            OperationTimeout: 30 * time.Second,
            PowerOnDelay:     3 * time.Second,
            PowerOffDelay:    10 * time.Second,
        },
    }
    
    // Real cooling devices
    coolingDevices := []thermalmgr.CoolingDeviceConfig{
        thermalmgr.NewFanDevice(
            "cpu_fan_1",
            "CPU Fan 1",
            "/sys/class/hwmon/hwmon1",
            1,    // PWM channel
            20.0, // Min speed
            100.0, // Max speed
            30.0,  // Initial speed
        ),
    }
    
    // Production thermal zones
    thermalZones := []thermalmgr.ThermalZoneConfig{
        {
            ID:               "cpu_zone",
            Name:             "CPU Thermal Zone",
            Enabled:          true,
            SensorIDs:        []string{"cpu_die_temp"},
            CoolingDeviceIDs: []string{"cpu_fan_1"},
            TargetTemp:       65.0,
            WarningTemp:      75.0,
            CriticalTemp:     85.0,
            EmergencyTemp:    95.0,
            PIDConfig: &thermalmgr.PIDConfig{
                Kp:         1.5,
                Ki:         0.15,
                Kd:         0.1,
                SampleTime: 2 * time.Second,
                OutputMin:  20.0,
                OutputMax:  100.0,
            },
        },
    }
}
```

## Best Practices

### 1. Sensor Configuration

- **Always define thresholds** for critical sensors
- **Use descriptive names and IDs** for easy identification
- **Configure appropriate location information** for physical context
- **Test with mock sensors first** before deploying to hardware
- **Implement comprehensive callbacks** for automated responses

### 2. Power Management

- **Define reasonable timeouts** for power operations
- **Use mock backends for testing** power sequences
- **Implement emergency shutdown callbacks** for thermal protection
- **Test all power state transitions** thoroughly

### 3. Thermal Management

- **Tune PID parameters** for your specific hardware
- **Define multiple thermal zones** for different areas
- **Use appropriate cooling device ranges** (don't run fans at 100% unnecessarily)
- **Implement gradual responses** rather than immediate maximum cooling

### 4. Testing and Validation

- **Use mock backends extensively** during development
- **Test failure scenarios** with mock failure simulation
- **Validate callback implementations** thoroughly
- **Monitor performance** of callback execution

### 5. Production Deployment

- **Start with conservative thresholds** and tune based on actual behavior
- **Monitor callback success rates** and execution times
- **Implement proper logging** in all callbacks
- **Have fallback mechanisms** for sensor or cooling failures

## Troubleshooting

### Common Issues

1. **Sensor not discovered**: Check hwmon path and pattern matching
2. **GPIO permission denied**: Ensure proper permissions for GPIO devices
3. **Thermal zone not responding**: Verify sensor IDs and cooling device IDs match
4. **PID controller oscillating**: Reduce Kp gain or increase sample time
5. **Mock sensors not working**: Ensure mock backend is enabled and configured

### Debugging Tools

- Enable verbose logging for all services
- Use mock backends to isolate hardware issues
- Monitor NATS subjects for inter-service communication
- Check callback execution success rates
- Validate configuration with service validation methods

This enhanced configuration system provides comprehensive control over BMC hardware monitoring and management while maintaining excellent testability through mock backends.