# u-bmc Features

This document provides a comprehensive overview of the features available or planned in the u-bmc project, organized by functional area.

## User Management & Authentication

### Authentication Methods
- **Local Users**: Native BMC user accounts with password authentication
- **LDAP Integration**: Support for LDAP directory services with DN-based authentication
- **Active Directory**: Integration with Microsoft Active Directory environments
- **Unix Users**: Support for system-level Unix user accounts
- **IPMI Users**: Traditional IPMI v2.0 user management compatibility
- **Redfish Users**: Modern Redfish account management support
- **NATS Users**: Service-level authentication for internal IPC
- **External OAuth**: Integration with external OAuth providers for federated authentication
- **JWT Tokens**: JSON Web Token support for API authentication and session management

### Authorization & Access Control
- **Role-based Access Control**: Granular permission management across services
- **Multi-source User Management**: Support for users from multiple authentication backends
- **Session Management**: Secure session handling with token-based authentication
- **API Key Management**: Service-to-service authentication using API keys

## Communication & IPC

### NATS-based Architecture
- **Embedded NATS Server**: High-performance message broker for inter-service communication
- **JetStream**: Persistent messaging and event streaming for reliable data delivery
- **NATS Micro Framework**: Lightweight microservice framework for service registration and discovery
- **Request/Reply Patterns**: Synchronous communication between services
- **Publish/Subscribe**: Asynchronous event-driven messaging
- **Inter-BMC Communication**: Support for multi-BMC coordination in cluster environments
- **Service Supervision**: OTP-style supervision trees for goroutine management and fault tolerance

### API Interfaces
- **ConnectRPC**: Modern RPC protocol with HTTP/1.1, HTTP/2, and HTTP/3 support
- **REST API**: RESTful endpoints via HTTP transcoding from protobuf definitions
- **gRPC Support**: Native gRPC service endpoints for high-performance clients
- **Redfish API**: Standards-compliant Redfish implementation (planned)
- **IPMI Server**: Legacy IPMI v2.0 compatibility layer (in progress)
- **JSON & Protobuf**: Dual content-type support for API flexibility

## Platform & Runtime Support

### Operating Systems
- **Linux**: Full support on standard Linux distributions
- **TamaGo**: Support for TamaGo microkernel environments (planned)
- **Containerized Deployment**: Docker and container runtime support

### Hardware Abstraction
- **GPIO Control**: Generic GPIO line management with platform-specific mappings
- **I2C/SMBus/PMBus**: Hardware bus communication for sensor and device management
- **HWMON Integration**: Linux hardware monitoring subsystem support
- **Platform Abstractions**: Pluggable hardware interface layer for different BMC platforms

## Hardware Management & Monitoring

### Sensor Monitoring
- **Multi-source Sensors**: HWMON, I2C, PMBus, and custom sensor support
- **Threshold Management**: Configurable warning and critical thresholds
- **Real-time Monitoring**: Continuous sensor data collection and event generation
- **Historical Data**: Sensor data persistence and trending
- **Event Generation**: Automated alerts based on sensor conditions

### Thermal Management
- **Thermal Zones**: Support for multiple thermal control zones
- **PID Controllers**: Advanced proportional-integral-derivative fan control
- **Manual Fan Control**: Direct fan speed override capabilities
- **Temperature-based Control**: Automatic fan speed adjustment based on thermal sensors
- **Thermal Policies**: Configurable thermal management strategies

### Power Management
- **Power State Control**: Host power on/off/reset/cycle operations
- **Power Sequencing**: Coordinated power rail management
- **Power Monitoring**: Real-time power consumption tracking
- **Power Policies**: Automated power management based on conditions

### LED Management
- **Status Indicators**: System status, fault, and identification LED control
- **Pattern Support**: Configurable LED blinking patterns and sequences
- **Visual Feedback**: LED-based system state indication

## Remote Access & Control

### KVM (Keyboard, Video, Mouse)
- **VNC Protocol**: Remote desktop access via VNC
- **Video Capture**: Host system video output capture and streaming
- **Input Injection**: Remote keyboard and mouse control
- **Web-based Access**: Browser-compatible KVM client integration

### Serial Console Access
- **Serial over LAN (SOL)**: Network-based serial console access
- **SSH Integration**: Secure shell access to host serial consoles
- **Console Multiplexing**: Support for multiple serial port access
- **Session Recording**: Optional console session logging and replay

### Remote Management
- **Web UI**: Modern web-based management interface using Svelte
- **TUI/Shell**: Text-based user interface via SSH
- **REST API Access**: Full management capabilities via HTTP APIs
- **Multi-protocol Support**: Access via multiple protocols simultaneously

## Security & Updates

### Security Framework
- **TLS 1.3**: Modern transport layer security for all communications
- **Certificate Management**: Automated certificate lifecycle management
- **Secure Boot**: Support for verified boot processes (planned)
- **2FA Support**: Two-factor authentication integration (planned)
- **Audit Logging**: Comprehensive security event logging

### Update Management
- **A/B Update System**: Dual-partition updates with automatic rollback
- **Signed Updates**: Cryptographically signed firmware and software updates
- **TUF Integration**: The Update Framework for supply chain security (planned)
- **Push Updates**: Remote update deployment capabilities
- **Integrity Verification**: Update verification and validation
- **Progressive Updates**: Staged rollout and canary deployment support

## Inventory & Asset Management

### Asset Discovery
- **FRU Discovery**: Field Replaceable Unit inventory via standard interfaces
- **Compile-time Configuration**: Static asset information embedding
- **Dynamic Discovery**: Runtime hardware detection and cataloging
- **Asset Tracking**: Serial numbers, part numbers, and asset tag management

### System Information
- **Hardware Inventory**: Comprehensive hardware component listing
- **Firmware Versions**: System and component firmware tracking
- **Network Configuration**: Network interface and connectivity information
- **System Health**: Overall system status and health indicators

## Configuration & Deployment

### Code as Configuration
- **Struct-based Config**: Type-safe configuration using Go structures
- **Service Options**: Programmatic service configuration and customization
- **Platform Profiles**: Hardware-specific configuration profiles
- **Runtime Reconfiguration**: Dynamic configuration updates without restart

### Multi-platform Support
- **Target System Support**: Multiple hardware platform definitions
- **Modular Architecture**: Pluggable components for different hardware configurations
- **Porting Framework**: Structured approach for adding new platform support

## Observability & Monitoring

### OpenTelemetry Integration
- **Distributed Tracing**: End-to-end request tracing across services
- **Metrics Collection**: Performance and operational metrics
- **Logging Integration**: Structured logging with trace correlation
- **Custom Instrumentation**: Service-specific observability hooks

### Telemetry Services
- **Performance Monitoring**: System and service performance tracking
- **Health Checks**: Service availability and readiness monitoring
- **Event Correlation**: Cross-service event tracking and analysis
- **Alerting**: Configurable alerting based on metrics and events

## Development & Integration

### API-First Design
- **Protobuf Schema**: Strongly-typed API definitions with validation
- **Schema Evolution**: Backward-compatible API versioning
- **Client Generation**: Auto-generated client libraries for multiple languages
- **API Documentation**: Comprehensive API reference and examples

### Service Architecture
- **Microservices**: Loosely-coupled service architecture
- **Event-driven Design**: Asynchronous communication patterns
- **Fault Tolerance**: Graceful degradation and error handling
- **Horizontal Scaling**: Support for multi-instance deployments

### Testing & Quality
- **Unit Testing**: Comprehensive test coverage for all components
- **Integration Testing**: End-to-end system testing
- **Mock Services**: Test doubles for development and testing
- **Continuous Integration**: Automated testing and validation

## Roadmap & Future Features

### Near-term (Now)
- Web UI v1 with power control, sensor monitoring, and user management
- Enhanced authentication and authorization
- Platform enablement for initial hardware targets
- API hardening and security improvements

### Medium-term (Next)
- Full KVM service implementation
- Serial-over-LAN with web terminal
- Complete update manager with A/B partitions
- Redfish API v1 compatibility layer

### Long-term (Later)
- Complete IPMI server implementation
- Advanced security features (2FA, secrets management)
- Enhanced observability and operations tooling
- Rootfs builder for reproducible deployments
- Performance optimization for constrained hardware

This feature list represents both implemented capabilities and planned enhancements. The u-bmc project follows a service-oriented architecture with strong emphasis on reliability, security, and operational excellence.