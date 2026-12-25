# Schema Separation Guidelines

This document outlines the proper separation of concerns between sensor and thermal schemas in the u-BMC project.

## Schema Organization

### sensor.proto - Sensor Data and Monitoring
The sensor schema contains all messages related to sensor data collection, readings, and alerts:

**Core Sensor Types:**
- `Sensor` - Individual sensor definition with readings
- `SensorContext` - Types of sensors (temperature, voltage, current, etc.)
- `SensorStatus` - Sensor operational status
- `SensorUnit` - Measurement units

**Sensor Data Messages:**
- `SensorReading` - Generic sensor reading data
- `SensorAlert` - Sensor threshold violations and alerts
- `SensorDataRequest/Response` - Requesting sensor data
- `SensorConfigRequest/Response` - Sensor configuration operations

**Key Principle:** sensor.proto focuses on **sensing and measurement**

### thermal.proto - Thermal Management and Control
The thermal schema contains all messages related to thermal zone management and active cooling control:

**Thermal Management Types:**
- `ThermalZone` - Thermal zones with target temperatures and control logic
- `CoolingDevice` - Active cooling devices (fans, pumps, etc.)
- `PIDSettings` - Control system parameters
- `ThermalZoneStatus` - Management status

**Thermal Control Messages:**
- `ThermalEmergencyAlert` - Emergency thermal management events
- `ThermalZoneTemperatureRequest/Response` - Zone-level temperature management
- `ThermalEventResponse` - Results of thermal management actions

**Key Principle:** thermal.proto focuses on **thermal management and control**

## Cross-Schema Usage

### Allowed Imports
Services are permitted to import and use types from both schemas when needed:

```go
// Thermal service importing sensor types for sensor data processing
import (
    v1alpha1 "github.com/u-bmc/u-bmc/api/gen/schema/v1alpha1"
)

// Can use both:
// - v1alpha1.SensorReading (from sensor.proto)
// - v1alpha1.ThermalZone (from thermal.proto)
```

### Usage Examples

#### Sensor Service (sensormon)
**Primary Focus:** Sensor readings and alerts
```go
// Creates sensor readings
reading := &v1alpha1.SensorReading{
    SensorId: "cpu_temp",
    Value: 45.2,
    Unit: "celsius",
}

// Sends sensor alerts
alert := &v1alpha1.SensorAlert{
    SensorId: "cpu_temp", 
    Value: 85.0,
    Severity: "critical",
}
```

**Cross-Schema Usage:** Can reference thermal zones when sensors are assigned to zones
```go
// Sensor can include thermal zone context
reading.ZoneName = &"cpu_zone"  // References thermal management concept
```

#### Thermal Service (thermalmgr)
**Primary Focus:** Thermal management and cooling control
```go
// Manages thermal zones
zone := &v1alpha1.ThermalZone{
    Name: "cpu_zone",
    TargetTemperature: &70.0,
    SensorNames: []string{"cpu_temp", "cpu_ambient"},
}

// Controls cooling devices  
coolingDevice := &v1alpha1.CoolingDevice{
    Name: "cpu_fan",
    CoolingPowerPercent: &75.0,
}
```

**Cross-Schema Usage:** Can process sensor data for thermal management decisions
```go
// Thermal service can consume sensor readings to make control decisions
func (t *ThermalMgr) processSensorReading(reading *v1alpha1.SensorReading) {
    // Use sensor data to adjust thermal zone control
}
```

## Message Flow Examples

### Temperature Monitoring Flow
1. **sensormon** reads temperature sensor → creates `SensorReading`
2. **sensormon** detects threshold violation → creates `SensorAlert` 
3. **thermalmgr** receives `SensorAlert` → creates `ThermalEmergencyAlert`
4. **powermgr** processes `ThermalEmergencyAlert` → takes emergency action

### Thermal Control Flow
1. **thermalmgr** monitors `ThermalZone` temperature
2. **thermalmgr** requests sensor data via `SensorDataRequest`
3. **sensormon** responds with `SensorDataResponse` 
4. **thermalmgr** adjusts `CoolingDevice` settings based on readings

## Schema Boundaries

### What Belongs in sensor.proto
- ✅ Individual sensor definitions and readings
- ✅ Sensor threshold violations and alerts  
- ✅ Sensor configuration and discovery
- ✅ Raw measurement data from hardware
- ❌ Thermal zone management logic
- ❌ Cooling device control
- ❌ PID control parameters

### What Belongs in thermal.proto  
- ✅ Thermal zone definitions and management
- ✅ Cooling device control and status
- ✅ Thermal management policies (PID settings)
- ✅ Emergency thermal management responses
- ✅ Zone-level temperature coordination
- ❌ Individual sensor readings
- ❌ Hardware sensor configuration  
- ❌ Low-level sensor alerts

## Best Practices

### 1. Clear Ownership
- **sensor.proto** owns sensor data and immediate sensor-level alerts  
- **thermal.proto** owns thermal management policies and cooling control

### 2. Appropriate Cross-References
- Sensors can reference thermal zones they contribute to
- Thermal zones can reference sensors they monitor
- Use string references (names/IDs) rather than embedding objects

### 3. Service Boundaries
- **sensormon** primarily creates sensor schema messages
- **thermalmgr** primarily creates thermal schema messages  
- Both services can consume messages from either schema as needed

### 4. Data Flow Design
- Sensor data flows: sensor.proto messages
- Control decisions: thermal.proto messages
- Emergency responses: thermal.proto messages (management concern)

## Migration Notes

Recent changes moved the following messages to maintain proper separation:

**Moved from thermal.proto to sensor.proto:**
- `ThermalSensorReading` → `SensorReading` (generalized)
- `ThermalAlert` → `SensorAlert` (generalized)  
- `TemperatureDataRequest` → `SensorDataRequest` (generalized)
- `SensorConfigRequest` → Already in sensor.proto

**Remained in thermal.proto:**
- `ThermalEmergencyAlert` (thermal management response)
- `ThermalZoneTemperatureRequest` (zone-level management)
- All cooling device and PID control messages

This separation ensures clean schema boundaries while allowing appropriate cross-schema usage for integrated thermal management functionality.