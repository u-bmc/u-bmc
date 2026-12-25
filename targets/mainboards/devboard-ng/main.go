// SPDX-License-Identifier: BSD-3-Clause

package main

import (
	"context"
	"runtime/debug"
	"time"

	v1alpha1 "github.com/u-bmc/u-bmc/api/gen/schema/v1alpha1"
	"github.com/u-bmc/u-bmc/pkg/cert"
	"github.com/u-bmc/u-bmc/service/kvmsrv"
	"github.com/u-bmc/u-bmc/service/ledmgr"
	"github.com/u-bmc/u-bmc/service/operator"
	"github.com/u-bmc/u-bmc/service/powermgr"
	"github.com/u-bmc/u-bmc/service/sensormon"
	"github.com/u-bmc/u-bmc/service/statemgr"
	"github.com/u-bmc/u-bmc/service/thermalmgr"
	"github.com/u-bmc/u-bmc/service/websrv"
)

func main() {
	// The device has only 512MB of RAM; limit memory usage to 256MB
	debug.SetMemoryLimit(256 * 1024 * 1024)

	// Configure enhanced sensor monitoring for devboard-ng
	sensorConfig := createDevboardNGSensorConfig()

	// Configure enhanced power management for devboard-ng
	powerConfig := createDevboardNGPowerConfig()

	// Configure enhanced thermal management for devboard-ng
	thermalConfig := createDevboardNGThermalConfig()

	// Configure state management
	stateConfig := []statemgr.Option{
		statemgr.WithServiceName("statemgr"),
		statemgr.WithServiceDescription("devboard-ng State Management Service"),
		statemgr.WithStreamName("DEVBOARD_NG_STATEMGR"),
		statemgr.WithStreamSubjects("devboard-ng.statemgr.state.>", "devboard-ng.statemgr.event.>"),
		statemgr.WithStreamRetention(0), // Keep forever for audit trail
		statemgr.WithHostManagement(true),
		statemgr.WithChassisManagement(true),
		statemgr.WithBMCManagement(true),
		statemgr.WithNumHosts(1),
		statemgr.WithNumChassis(1),
		statemgr.WithStateTimeout(10 * time.Second),
		statemgr.WithBroadcastStateChanges(true),
		statemgr.WithPersistStateChanges(false),
	}

	webConfig := []websrv.Option{
		websrv.WithServiceName("websrv"),
		websrv.WithAddr(":443"),
		websrv.WithWebUI(false),
		websrv.WithWebUIPath("/opt/u-bmc/webui"),
		websrv.WithReadTimeout(30 * time.Second),
		websrv.WithWriteTimeout(30 * time.Second),
		websrv.WithIdleTimeout(120 * time.Second),
		websrv.WithRmemMax("7500000"),
		websrv.WithWmemMax("7500000"),
		websrv.WithCertificateType(cert.CertificateTypeSelfSigned),
		websrv.WithHostname("devboard-ng-bmc.local"),
		websrv.WithCertPath("/var/cache/cert/devboard-ng-cert.pem"),
		websrv.WithKeyPath("/var/cache/cert/devboard-ng-key.pem"),
		websrv.WithAlternativeNames("devboard-ng-bmc"),
	}

	ledComponents := map[string]ledmgr.ComponentConfig{
		"host0": {
			Name:    "host0",
			Type:    "host",
			Enabled: true,
			LEDs: map[ledmgr.LEDType]ledmgr.LEDConfig{
				ledmgr.LEDTypePower: {
					Type:    ledmgr.LEDTypePower,
					Enabled: true,
					Backend: ledmgr.BackendTypeGPIO,
					GPIO: ledmgr.LEDGPIOConfig{
						Line:        "POWER_LED",
						ActiveState: ledmgr.ActiveHigh,
					},
				},
				ledmgr.LEDTypeStatus: {
					Type:    ledmgr.LEDTypeStatus,
					Enabled: true,
					Backend: ledmgr.BackendTypeGPIO,
					GPIO: ledmgr.LEDGPIOConfig{
						Line:        "STATUS_LED",
						ActiveState: ledmgr.ActiveHigh,
					},
				},
				ledmgr.LEDTypeError: {
					Type:    ledmgr.LEDTypeError,
					Enabled: true,
					Backend: ledmgr.BackendTypeGPIO,
					GPIO: ledmgr.LEDGPIOConfig{
						Line:        "ERROR_LED",
						ActiveState: ledmgr.ActiveHigh,
					},
				},
				ledmgr.LEDTypeIdentify: {
					Type:    ledmgr.LEDTypeIdentify,
					Enabled: true,
					Backend: ledmgr.BackendTypeGPIO,
					GPIO: ledmgr.LEDGPIOConfig{
						Line:        "IDENTIFY_LED",
						ActiveState: ledmgr.ActiveHigh,
					},
				},
			},
			OperationTimeout: ledmgr.DefaultOperationTimeout,
			BlinkInterval:    ledmgr.DefaultBlinkInterval,
		},
	}

	ledConfig := []ledmgr.Option{
		ledmgr.WithServiceName("ledmgr"),
		ledmgr.WithServiceDescription("devboard-ng LED Management Service"),
		ledmgr.WithGPIOChip("/dev/gpiochip0"),
		ledmgr.WithDefaultBackend(ledmgr.BackendTypeGPIO),
		ledmgr.WithComponents(ledComponents),
		ledmgr.WithHostManagement(true),
		ledmgr.WithChassisManagement(false),
		ledmgr.WithBMCManagement(false),
		ledmgr.WithNumHosts(1),
		ledmgr.WithDefaultOperationTimeout(5 * time.Second),
		ledmgr.WithDefaultBlinkInterval(500 * time.Millisecond),
	}

	kvmConfig := []kvmsrv.Option{
		kvmsrv.WithServiceName("devboard-ng-kvm"),
		kvmsrv.WithVideoDevice("/dev/video0"),
		kvmsrv.WithVideoResolution(1920, 1080),
		kvmsrv.WithVideoFPS(30),
		kvmsrv.WithVNCPort(5900),
		kvmsrv.WithHTTPPort(8080),
		kvmsrv.WithVNC(true),
		kvmsrv.WithHTTP(true),
		kvmsrv.WithUSB(false),
		kvmsrv.WithVNCMaxClients(2),
		kvmsrv.WithHTTPMaxClients(5),
		kvmsrv.WithJPEGQuality(80),
		kvmsrv.WithUSBGadgetName("devboard-ng-kvm"),
		kvmsrv.WithClientTimeout(10 * time.Minute),
		kvmsrv.WithFrameTimeout(5 * time.Second),
		kvmsrv.WithBufferCount(4),
	}

	if err := operator.New(
		operator.WithServiceName("devboard-ng-operator"),
		// Init on this platform handles mounts; keep operator startup resilient.
		operator.WithMountCheck(false),
		// Not implemented yet
		operator.WithoutConsolesrv(),
		operator.WithoutInventorymgr(),
		operator.WithoutIpmisrv(),
		operator.WithoutTelemetry(),
		operator.WithoutUpdatemgr(),
		operator.WithoutUsermgr(),
		operator.WithoutSecuritymgr(),
		// Implemented with enhanced configuration
		operator.WithStatemgr(stateConfig...),
		operator.WithWebsrv(webConfig...),
		operator.WithSensormon(sensorConfig...),
		operator.WithPowermgr(powerConfig...),
		operator.WithThermalmgr(thermalConfig...),
		operator.WithLedmgr(ledConfig...),
		operator.WithKvmsrv(kvmConfig...),
	).Run(context.Background(), nil); err != nil {
		panic(err)
	}
}

// createDevboardNGSensorConfig creates comprehensive sensor configuration for devboard-ng.
// The board has multiple temperature zones, power rails,
// and cooling requirements that need careful monitoring.
func createDevboardNGSensorConfig() []sensormon.Option {
	// Define comprehensive sensor definitions for devboard-ng
	sensors := []sensormon.SensorDefinition{
		// CPU temperature sensors
		{
			ID:          "cpu_temp",
			Name:        "CPU Temperature",
			Description: "Main CPU die temperature",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone:      "cpu",
				Position:  "die",
				Component: "CPU_MAIN",
				Coordinates: map[string]string{
					"socket": "main",
					"type":   "main_processor",
				},
			},
			UpperThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(80.0), // Higher threshold for performance CPU
				Critical: ptrFloat64(90.0),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"coretemp",
				"temp1_input",
				"temp1_input", "temp1_label",
			),
			CustomAttributes: map[string]string{
				"thermal_zone": "cpu_zone",
				"sensor_type":  "cpu_die",
				"device_role":  "main_processor",
			},
		},
		// FPGA temperature sensor
		{
			ID:          "fpga_temp",
			Name:        "FPGA Temperature",
			Description: "FPGA die temperature",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone:      "fpga",
				Position:  "center",
				Component: "FPGA_MAIN",
				Coordinates: map[string]string{
					"function":    "accelerator",
					"criticality": "high",
				},
			},
			UpperThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(75.0), // FPGA runs hotter under load
				Critical: ptrFloat64(85.0),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"fpga_temp|xilinx.*",
				"temp1_input",
				"temp1_input", "temp1_label",
			),
			CustomAttributes: map[string]string{
				"thermal_zone": "fpga_zone",
				"sensor_type":  "fpga_die",
				"device_role":  "accelerator",
			},
		},
		// Memory temperature sensors
		{
			ID:          "dimm_temp_1",
			Name:        "DIMM Temperature 1",
			Description: "Memory module 1 temperature",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone:      "memory",
				Position:  "slot_1",
				Component: "DIMM_1",
			},
			UpperThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(70.0),
				Critical: ptrFloat64(80.0),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"i2c-.*-1a",
				"temp1_input",
				"temp1_input",
			),
			CustomAttributes: map[string]string{
				"thermal_zone": "memory_zone",
				"sensor_type":  "memory",
				"buffer_role":  "main_memory",
			},
		},
		{
			ID:          "dimm_temp_2",
			Name:        "DIMM Temperature 2",
			Description: "Memory module 2 temperature",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone:      "memory",
				Position:  "slot_2",
				Component: "DIMM_2",
			},
			UpperThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(70.0),
				Critical: ptrFloat64(80.0),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"i2c-.*-1b",
				"temp1_input",
				"temp1_input",
			),
			CustomAttributes: map[string]string{
				"thermal_zone": "memory_zone",
				"sensor_type":  "memory",
				"buffer_role":  "main_memory",
			},
		},
		// Storage temperature
		{
			ID:          "ssd_temp",
			Name:        "SSD Temperature",
			Description: "NVMe SSD temperature",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone:      "storage",
				Position:  "nvme_slot",
				Component: "SSD_MAIN",
			},
			UpperThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(65.0),
				Critical: ptrFloat64(75.0),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"nvme.*",
				"temp1_input",
				"temp1_input", "temp1_label",
			),
			CustomAttributes: map[string]string{
				"thermal_zone": "storage_zone",
				"sensor_type":  "nvme_ssd",
				"storage_role": "main_storage",
			},
		},
		// Network interface temperature
		{
			ID:          "nic_temp",
			Name:        "Network Interface Temperature",
			Description: "High-speed network interface temperature",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_TEMPERATURE,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_CELSIUS,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone:      "network",
				Position:  "nic_slot",
				Component: "NIC_MAIN",
			},
			UpperThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(70.0),
				Critical: ptrFloat64(80.0),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"ixgbe.*|i40e.*",
				"temp1_input",
				"temp1_input",
			),
			CustomAttributes: map[string]string{
				"thermal_zone": "network_zone",
				"sensor_type":  "network_interface",
				"network_role": "data",
			},
		},
		// Fan speed sensors
		{
			ID:          "cpu_fan",
			Name:        "CPU Cooling Fan",
			Description: "CPU cooling fan for main processor",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_TACH,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_RPM,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone:     "cooling",
				Position: "cpu_area",
			},
			LowerThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(1000.0),
				Critical: ptrFloat64(700.0),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"nct6775|it87",
				"fan1_input",
				"fan1_input", "fan1_label",
			),
			CustomAttributes: map[string]string{
				"cooling_device": "cpu_fan_control",
				"fan_type":       "cpu_cooler",
			},
		},
		{
			ID:          "case_fan_1",
			Name:        "Case Fan 1",
			Description: "Front intake fan for system cooling",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_TACH,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_RPM,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone:     "cooling",
				Position: "front_intake",
			},
			LowerThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(800.0),
				Critical: ptrFloat64(500.0),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"nct6775|it87",
				"fan2_input",
				"fan2_input", "fan2_label",
			),
			CustomAttributes: map[string]string{
				"cooling_device": "case_fan_1_control",
				"fan_type":       "intake_fan",
			},
		},
		{
			ID:          "case_fan_2",
			Name:        "Case Fan 2",
			Description: "Rear exhaust fan for system cooling",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_TACH,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_RPM,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone:     "cooling",
				Position: "rear_exhaust",
			},
			LowerThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(800.0),
				Critical: ptrFloat64(500.0),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"nct6775|it87",
				"fan3_input",
				"fan3_input", "fan3_label",
			),
			CustomAttributes: map[string]string{
				"cooling_device": "case_fan_2_control",
				"fan_type":       "exhaust_fan",
			},
		},
		// Power rail sensors
		{
			ID:          "12v_main",
			Name:        "12V Main Rail",
			Description: "Main 12V power supply for system",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_VOLTAGE,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_VOLTS,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone:      "psu",
				Component: "PSU_MAIN",
			},
			UpperThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(12.6),
				Critical: ptrFloat64(13.2),
			},
			LowerThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(11.4),
				Critical: ptrFloat64(10.8),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"nct6775|it87",
				"in0_input",
				"in0_input", "in0_label",
			),
		},
		{
			ID:          "5v_rail",
			Name:        "5V Rail",
			Description: "5V power rail for peripherals",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_VOLTAGE,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_VOLTS,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone:      "psu",
				Component: "PSU_MAIN",
			},
			UpperThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(5.25),
				Critical: ptrFloat64(5.5),
			},
			LowerThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(4.75),
				Critical: ptrFloat64(4.5),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"nct6775|it87",
				"in1_input",
				"in1_input", "in1_label",
			),
		},
		// Power consumption sensors
		{
			ID:          "system_power",
			Name:        "System Power Consumption",
			Description: "Total system power draw",
			Context:     v1alpha1.SensorContext_SENSOR_CONTEXT_POWER,
			Unit:        v1alpha1.SensorUnit_SENSOR_UNIT_WATTS,
			Backend:     sensormon.BackendTypeHwmon,
			Location: sensormon.Location{
				Zone: "system",
			},
			UpperThresholds: &sensormon.Threshold{
				Warning:  ptrFloat64(450.0),
				Critical: ptrFloat64(500.0),
			},
			Enabled: true,
			HwmonConfig: sensormon.NewHwmonSensorConfigWithPattern(
				"nct6775|it87",
				"power1_input",
				"power1_input", "power1_label",
			),
			CustomAttributes: map[string]string{
				"power_type": "system_total",
				"usage":      "system",
			},
		},
	}

	// Configure sensor event callbacks for devboard-ng
	callbacks := sensormon.SensorCallbacks{
		OnSensorRead: func(sensorID string, event sensormon.SensorEvent, data interface{}) error {
			// Log critical sensor reads
			return nil
		},
		OnThresholdWarning: func(sensorID string, event sensormon.SensorEvent, data interface{}) error {
			// Handle warning thresholds - adjust cooling
			if sensorID == "fpga_temp" || sensorID == "cpu_temp" {
				// Increase cooling for critical components
				return increaseCooling(sensorID, 15)
			}
			return nil
		},
		OnThresholdCritical: func(sensorID string, event sensormon.SensorEvent, data interface{}) error {
			// Handle critical thresholds
			if sensorID == "fpga_temp" {
				// FPGA overheating can damage the board
				return triggerFPGAThermalProtection()
			}
			if sensorID == "cpu_temp" {
				// CPU overheating affects performance
				return triggerCPUThermalThrottling()
			}
			return triggerEmergencyCooling()
		},
		OnSensorError: func(sensorID string, event sensormon.SensorEvent, data interface{}) error {
			// Handle sensor communication errors
			return handleSensorFailure(sensorID)
		},
	}

	return []sensormon.Option{
		sensormon.WithServiceName("devboard-ng-sensormon"),
		sensormon.WithServiceDescription("devboard-ng Sensor Monitoring"),
		sensormon.WithHwmonPath("/sys/class/hwmon"),
		sensormon.WithGPIOChipPath("/dev/gpiochip0"),
		sensormon.WithMonitoringInterval(2 * time.Second),
		sensormon.WithThresholdCheckInterval(5 * time.Second),
		sensormon.WithSensorTimeout(3 * time.Second),
		// Enable hwmon sensors with auto-discovery
		sensormon.WithHwmonSensors(true),
		sensormon.WithGPIOSensors(true),
		sensormon.WithoutMockSensors(),
		sensormon.WithThresholdMonitoring(true),
		sensormon.WithAutoDiscovery(true),
		sensormon.WithBroadcastSensorReadings(true),
		sensormon.WithPersistSensorData(false), // Don't persist
		sensormon.WithStreamName("DEVBOARD_NG_SENSORMON"),
		sensormon.WithStreamSubjects("devboard-ng.sensormon.data.>", "devboard-ng.sensormon.events.>"),
		sensormon.WithMaxConcurrentReads(16),
		// Enhanced configuration
		sensormon.WithSensorDefinitions(sensors...),
		sensormon.WithCallbacks(callbacks),
		// Thermal integration
		sensormon.WithThermalIntegration(true),
		sensormon.WithThermalMgrEndpoint("devboard-ng-thermalmgr"),
		sensormon.WithTemperatureUpdateInterval(3 * time.Second),
		sensormon.WithThermalAlerts(true),
		sensormon.WithWarningTempThreshold(75.0),
		sensormon.WithCriticalTempThreshold(85.0),
		sensormon.WithEmergencyResponseDelay(2 * time.Second),
	}
}

// createDevboardNGPowerConfig creates power management configuration for devboard-ng.
func createDevboardNGPowerConfig() []powermgr.Option {
	// Define power management components with GPIO control
	hostComponents := map[string]powermgr.ComponentConfig{
		"host0": {
			Name:    "host0",
			Type:    "host",
			Enabled: true,
			Backend: powermgr.BackendTypeGPIO,
			GPIO: &powermgr.GPIOConfig{
				PowerButton: powermgr.GPIOLineConfig{
					Line:         "PWR_BTN_OUT",
					Direction:    powermgr.DirectionOutput,
					ActiveState:  powermgr.ActiveLow,
					InitialValue: 1,
					Bias:         powermgr.BiasDisabled,
				},
				ResetButton: powermgr.GPIOLineConfig{
					Line:         "RST_BTN_OUT",
					Direction:    powermgr.DirectionOutput,
					ActiveState:  powermgr.ActiveLow,
					InitialValue: 1,
					Bias:         powermgr.BiasDisabled,
				},
				PowerStatus: powermgr.GPIOLineConfig{
					Line:        "PWROK_PS_BMC",
					Direction:   powermgr.DirectionInput,
					ActiveState: powermgr.ActiveHigh,
					Bias:        powermgr.BiasPullDown,
				},
			},
			OperationTimeout: 30 * time.Second,
			PowerOnDelay:     2 * time.Second,
			PowerOffDelay:    10 * time.Second,
			ResetDelay:       1 * time.Second,
			ForceOffDelay:    15 * time.Second,
		},
	}

	// Configure power event callbacks
	callbacks := powermgr.PowerCallbacks{
		OnPowerOn: func(componentName string, event powermgr.PowerEvent, data interface{}) error {
			// Handle power on
			return initializeSystem(componentName)
		},
		OnPowerOff: func(componentName string, event powermgr.PowerEvent, data interface{}) error {
			// Handle power off
			return shutdownGracefully(componentName)
		},
		OnReset: func(componentName string, event powermgr.PowerEvent, data interface{}) error {
			// Handle reset
			return restartServices(componentName)
		},
		OnEmergencyShutdown: func(componentName string, event powermgr.PowerEvent, data interface{}) error {
			// Handle emergency thermal shutdown - protect hardware
			return emergencyShutdown(componentName, data)
		},
		OnThermalThrottling: func(componentName string, event powermgr.PowerEvent, data interface{}) error {
			// Handle thermal throttling
			return reduceLoad(componentName, 25) // 25% reduction
		},
	}

	return []powermgr.Option{
		powermgr.WithServiceName("devboard-ng-powermgr"),
		powermgr.WithServiceDescription("devboard-ng Power Management"),
		powermgr.WithGPIOChip("/dev/gpiochip0"),
		powermgr.WithDefaultBackend(powermgr.BackendTypeGPIO),
		// Component configuration
		powermgr.WithComponents(hostComponents),
		powermgr.WithHostManagement(true),
		powermgr.WithChassisManagement(true),
		powermgr.WithBMCManagement(true),
		powermgr.WithNumHosts(1),
		powermgr.WithNumChassis(1),
		powermgr.WithDefaultOperationTimeout(30 * time.Second),
		// State reporting
		powermgr.WithStateReporting(true),
		powermgr.WithStateReportingSubjectPrefix("devboard-ng.powermgr.state"),
		// Thermal response
		powermgr.WithThermalResponse(true),
		powermgr.WithEmergencyResponseDelay(5 * time.Second),
		powermgr.WithEmergencyShutdown(true),
		powermgr.WithShutdownTemperatureLimit(100.0), // High threshold for performance system
		powermgr.WithShutdownComponents([]string{"host"}),
		powermgr.WithMaxEmergencyAttempts(3),
		powermgr.WithEmergencyAttemptInterval(5 * time.Second),
		// Callbacks
		powermgr.WithCallbacks(callbacks),
	}
}

// createDevboardNGThermalConfig creates thermal management configuration for devboard-ng.
func createDevboardNGThermalConfig() []thermalmgr.Option {
	// Define cooling devices
	coolingDevices := []thermalmgr.CoolingDeviceConfig{
		thermalmgr.NewFanDevice("cpu_fan_control", "CPU Fan Control", "/sys/class/hwmon/hwmon1", 1, 30.0, 100.0, 40.0),
		thermalmgr.NewFanDevice("case_fan_1_control", "Front Intake Fan", "/sys/class/hwmon/hwmon1", 2, 20.0, 100.0, 35.0),
		thermalmgr.NewFanDevice("case_fan_2_control", "Rear Exhaust Fan", "/sys/class/hwmon/hwmon1", 3, 20.0, 100.0, 35.0),
	}

	// Define thermal zones
	thermalZones := []thermalmgr.ThermalZoneConfig{
		// CPU thermal zone
		{
			ID:               "cpu_zone",
			Name:             "CPU Thermal Zone",
			Description:      "Main CPU thermal management",
			Enabled:          true,
			SensorIDs:        []string{"cpu_temp"},
			CoolingDeviceIDs: []string{"cpu_fan_control"},
			TargetTemp:       70.0, // Lower target for performance
			WarningTemp:      80.0,
			CriticalTemp:     90.0,
			EmergencyTemp:    100.0,
			PIDConfig: &thermalmgr.PIDConfig{
				Kp:         2.0, // More aggressive response
				Ki:         0.2,
				Kd:         0.15,
				SampleTime: 1 * time.Second, // Faster response
				OutputMin:  30.0,            // Higher minimum cooling
				OutputMax:  100.0,
			},
			CustomAttributes: map[string]string{
				"priority":  "critical",
				"zone_type": "cpu_performance",
			},
		},
		// FPGA thermal zone
		{
			ID:               "fpga_zone",
			Name:             "FPGA Thermal Zone",
			Description:      "FPGA thermal management",
			Enabled:          true,
			SensorIDs:        []string{"fpga_temp"},
			CoolingDeviceIDs: []string{"case_fan_1_control", "case_fan_2_control"},
			TargetTemp:       65.0, // Lower target for FPGA stability
			WarningTemp:      75.0,
			CriticalTemp:     85.0,
			EmergencyTemp:    95.0,
			PIDConfig: &thermalmgr.PIDConfig{
				Kp:         1.8,
				Ki:         0.18,
				Kd:         0.12,
				SampleTime: 1 * time.Second,
				OutputMin:  25.0,
				OutputMax:  100.0,
			},
			CustomAttributes: map[string]string{
				"priority":  "critical",
				"zone_type": "fpga",
			},
		},
		// Memory thermal zone
		{
			ID:               "memory_zone",
			Name:             "Memory Thermal Zone",
			Description:      "Memory thermal management",
			Enabled:          true,
			SensorIDs:        []string{"dimm_temp_1", "dimm_temp_2"},
			CoolingDeviceIDs: []string{"case_fan_1_control"},
			TargetTemp:       60.0,
			WarningTemp:      70.0,
			CriticalTemp:     80.0,
			EmergencyTemp:    90.0,
			PIDConfig: &thermalmgr.PIDConfig{
				Kp:         1.2,
				Ki:         0.1,
				Kd:         0.08,
				SampleTime: 2 * time.Second,
				OutputMin:  20.0,
				OutputMax:  80.0,
			},
			CustomAttributes: map[string]string{
				"priority":  "high",
				"zone_type": "memory_buffer",
			},
		},
		// Storage thermal zone
		{
			ID:               "storage_zone",
			Name:             "Storage Thermal Zone",
			Description:      "Storage thermal management",
			Enabled:          true,
			SensorIDs:        []string{"ssd_temp"},
			CoolingDeviceIDs: []string{"case_fan_2_control"},
			TargetTemp:       55.0,
			WarningTemp:      65.0,
			CriticalTemp:     75.0,
			EmergencyTemp:    85.0,
			PIDConfig: &thermalmgr.PIDConfig{
				Kp:         1.0,
				Ki:         0.08,
				Kd:         0.05,
				SampleTime: 3 * time.Second,
				OutputMin:  15.0,
				OutputMax:  70.0,
			},
			CustomAttributes: map[string]string{
				"priority":  "medium",
				"zone_type": "storage",
			},
		},
		// Network interface thermal zone
		{
			ID:               "network_zone",
			Name:             "Network Interface Zone",
			Description:      "Network interface thermal management",
			Enabled:          true,
			SensorIDs:        []string{"nic_temp"},
			CoolingDeviceIDs: []string{"case_fan_1_control", "case_fan_2_control"},
			TargetTemp:       60.0,
			WarningTemp:      70.0,
			CriticalTemp:     80.0,
			EmergencyTemp:    90.0,
			PIDConfig: &thermalmgr.PIDConfig{
				Kp:         1.1,
				Ki:         0.09,
				Kd:         0.06,
				SampleTime: 2 * time.Second,
				OutputMin:  20.0,
				OutputMax:  75.0,
			},
			CustomAttributes: map[string]string{
				"priority":  "high",
				"zone_type": "network_interface",
			},
		},
	}

	// Configure thermal event callbacks
	callbacks := thermalmgr.ThermalCallbacks{
		OnTemperatureWarning: func(zoneName string, event thermalmgr.ThermalEvent, data interface{}) error {
			// Handle temperature warnings
			return adjustLoadForThermal(zoneName, "warning")
		},
		OnTemperatureCritical: func(zoneName string, event thermalmgr.ThermalEvent, data interface{}) error {
			// Handle critical temperatures
			if zoneName == "fpga_zone" {
				return protectFPGAFromOverheat()
			}
			return adjustLoadForThermal(zoneName, "critical")
		},
		OnEmergencyShutdown: func(zoneName string, event thermalmgr.ThermalEvent, data interface{}) error {
			// Handle emergency shutdown
			return emergencyShutdown(zoneName, data)
		},
		OnCoolingEngaged: func(zoneName string, event thermalmgr.ThermalEvent, data interface{}) error {
			// Handle cooling engagement
			return logCoolingEvent(zoneName, data)
		},
	}

	return []thermalmgr.Option{
		thermalmgr.WithServiceName("devboard-ng-thermalmgr"),
		thermalmgr.WithServiceDescription("devboard-ng Thermal Management"),
		thermalmgr.WithThermalControl(true),
		thermalmgr.WithThermalControlInterval(1 * time.Second), // Faster control for performance
		thermalmgr.WithEmergencyCheckInterval(500 * time.Millisecond),
		thermalmgr.WithDefaultPIDSampleTime(1 * time.Second),
		thermalmgr.WithMaxThermalZones(16),
		thermalmgr.WithMaxCoolingDevices(8),
		thermalmgr.WithHwmonPath("/sys/class/hwmon"),
		thermalmgr.WithDiscovery(true),
		// Aggressive temperature thresholds
		thermalmgr.WithTemperatureThresholds(75.0, 85.0, 95.0),
		// More responsive PID defaults
		thermalmgr.WithDefaultPIDConfig(1.5, 0.15, 0.1),
		thermalmgr.WithOutputRange(0.0, 100.0),
		// Integration with other services
		thermalmgr.WithSensorIntegration(true),
		thermalmgr.WithSensormonEndpoint("devboard-ng-sensormon"),
		thermalmgr.WithPowerIntegration(true),
		thermalmgr.WithPowermgrEndpoint("devboard-ng-powermgr"),
		// Data persistence disabled
		thermalmgr.WithoutPersistThermalData(),
		// Aggressive emergency response
		thermalmgr.WithEmergencyResponse(true),
		thermalmgr.WithEmergencyResponseDelay(1 * time.Second), // Faster response
		thermalmgr.WithFailsafeCoolingLevel(100.0),
		// Enhanced configuration
		thermalmgr.WithThermalZones(thermalZones...),
		thermalmgr.WithCoolingDevices(coolingDevices...),
		thermalmgr.WithCallbacks(callbacks),
		thermalmgr.WithoutMockMode(), // Use real hardware
	}
}

// Helper function to create float64 pointers
func ptrFloat64(f float64) *float64 {
	return &f
}

// Callback implementation stubs
func increaseCooling(sensorID string, percent int) error {
	// Implementation would increase cooling
	return nil
}

func triggerFPGAThermalProtection() error {
	// Implementation would protect FPGA from overheating
	return nil
}

func triggerCPUThermalThrottling() error {
	// Implementation would throttle CPU to protect from overheating
	return nil
}

func triggerEmergencyCooling() error {
	// Implementation would engage maximum cooling
	return nil
}

func handleSensorFailure(sensorID string) error {
	// Implementation would handle sensor failures
	return nil
}

func initializeSystem(componentName string) error {
	// Implementation would initialize the system
	return nil
}

func shutdownGracefully(componentName string) error {
	// Implementation would shut the system down cleanly
	return nil
}

func restartServices(componentName string) error {
	// Implementation would restart the services after reset
	return nil
}

func emergencyShutdown(componentName string, data interface{}) error {
	// Implementation would handle emergency shutdown
	return nil
}

func reduceLoad(componentName string, percent int) error {
	// Implementation would reduce the load for thermal management
	return nil
}

func adjustLoadForThermal(zoneName, severity string) error {
	// Implementation would adjust the load based on thermal conditions
	return nil
}

func protectFPGAFromOverheat() error {
	// Implementation would protect FPGA from overheating
	return nil
}

func logCoolingEvent(zoneName string, data interface{}) error {
	// Implementation would log cooling events
	return nil
}
