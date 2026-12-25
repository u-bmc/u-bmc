# u-bmc Missing Features and Implementation Tasks

This document is a comprehensive inventory of missing features, incomplete implementations, and gaps across the u-bmc stack. It complements docs/roadmap.md by providing detailed, technical task lists organized by category.

**Last updated:** 2025-10-31

## Overview

u-bmc is a modern BMC stack in active development. This document catalogs:
- Services with stub implementations (mock responses)
- Missing protobuf endpoints and handlers
- Documentation gaps
- Incomplete features mentioned in roadmap
- Test coverage gaps
- Hardware integration gaps
- Security feature gaps
- Platform enablement tasks

---

## 1. Services with Mock/Stub Implementations

### 1.1 User Manager (usermgr)

**Status:** Partially implemented with mock responses
**Location:** `/service/usermgr/`
**Severity:** High

Mock implementations return placeholder data for all user operations:

- `HandleUserCreate` - Returns mock user with only username set
- `HandleUserInfo` - Returns hardcoded "mockuser" user
- `HandleUserUpdate` - Echo returns request user without validation
- `HandleUserDelete` - Returns empty success response
- `HandleUserList` - Returns hardcoded admin/operator users
- `HandleUserChangePassword` - Returns empty success response
- `HandleUserResetPassword` - Returns empty password response
- `HandleUserAuthenticate` - Returns empty success response

**Missing implementations:**
- Persistent user storage (file, database, LDAP backend)
- Password hashing with configurable algorithms (bcrypt, argon2id, scrypt, PBKDF2)
- Password validation and policy enforcement
- User lockout mechanisms with timeout and attempt tracking
- Account expiration and password expiration tracking
- LDAP/AD integration for directory services
- Unix user integration (/etc/passwd synchronization)
- Redfish account linking
- NATS account creation and permission management
- User session management and token generation
- Audit logging for user operations
- User import/export functionality
- Multi-factor authentication (TOTP, U2F)
- Role-based access control (RBAC) enforcement

**Configuration needed:**
- User database backend selection
- Password hashing algorithm and iteration counts
- Password policy (min length, complexity, history)
- Account lockout policy (threshold, duration, reset time)
- User sync sources (local, LDAP, AD, Unix)

### 1.2 Inventory Manager (inventorymgr)

**Status:** Partially implemented with mock responses
**Location:** `/service/inventorymgr/`
**Severity:** High

Mock implementations return hardcoded inventory data:

- `HandleAssetInfo` - Returns mock manufacturer/serial/part number
- `HandleAssetList` - Returns single mock asset
- `HandleAssetUpdate` - Returns empty success response

**Missing implementations:**
- Hardware discovery and enumeration (DMI/SMBIOS on x86, device tree on ARM)
- Chassis information parsing
- Power supply inventory and status
- Memory module enumeration and error correction info
- Network interface enumeration (MAC addresses, link status)
- Storage device discovery (drives, arrays, backplanes)
- Firmware version tracking (BMC, BIOS, NIC, controllers)
- FRU (Field Replaceable Unit) data parsing and management
- Component serial number and part number database
- Asset tag management
- Manufacture date tracking
- Warranty information
- Environmental monitoring data collection (temperatures, voltages, fan speeds)
- Component health status aggregation
- Hot-swap device detection and notification
- Inventory change events

**Data sources needed:**
- `/sys/devices/virtual/dmi/id/` (x86 systems)
- `/proc/meminfo` and memory error logs
- `/sys/class/net/` (network interfaces)
- `/sys/block/` (storage devices)
- hwmon devices (sensors)
- Custom platform definitions in targets/

### 1.3 Security Manager (securitymgr)

**Status:** Stub only (no implementation)
**Location:** `/service/securitymgr/`
**Severity:** Critical

Currently only logs start/stop messages.

**Missing implementations:**
- TLS certificate management (generation, renewal, revocation)
- Certificate chain validation
- Cryptographic key storage and protection
- Secrets management (API keys, credentials)
- Access control policy enforcement
- Audit logging for security events
- Intrusion detection and alerting
- Security patch management
- Firmware signing and verification
- Secure boot integration
- SELinux/AppArmor policy management
- Network security policy (firewall rules)
- IP whitelist/blacklist management
- Rate limiting and DDoS protection
- Session security (CSRF tokens, cookie flags)
- Password reset link expiration and single-use enforcement
- Failed login attempt tracking and alerting

**Features needed:**
- Certificate lifecycle management (auto-renewal)
- Secrets rotation policies
- Compliance audit trails
- Security scanning integration
- Vulnerability notification system
- Access revocation on user disable

### 1.4 Console Server (consolesrv)

**Status:** Stub only (no implementation)
**Location:** `/service/consolesrv/`
**Severity:** High

Currently only logs start/stop messages.

**Missing implementations:**
- Serial console capture from host UART
- Terminal emulation (VT100/ANSI support)
- Browser-based terminal UI integration with websrv
- WebSocket tunneling for terminal I/O
- IPMI SOL (Serial-over-LAN) v2.0 protocol support
- Flow control (XON/XOFF)
- Replay buffer for console history
- Audit logging with optional redaction (passwords, secrets)
- Terminal session recording
- Concurrent console session management
- Session timeout and disconnect handling
- Baud rate configuration
- Parity and stop bit configuration
- Line discipline selection
- Serial port device selection and configuration
- Connection recovery and reconnection
- Bandwidth optimization
- Compression for slow connections

**Device integration:**
- `/dev/tty*` serial device access
- udev device monitoring
- Platform-specific serial port mappings (see targets/)

---

## 2. Update Manager (updatemgr)

**Status:** Stub only (no implementation)
**Location:** `/service/updatemgr/`
**Severity:** High

Currently only logs start/stop messages.

**Missing implementations:**
- Firmware image download and staging
- A/B image layout management
- Image integrity verification (checksums, signatures)
- Image provenance tracking (SBOMs, build metadata)
- Rollback mechanism with fallback to previous version
- Update progress reporting
- Service quiescing before update
- Atomic update application
- Failure recovery and rollback triggers
- Update scheduling and notifications
- Dependency resolution for multi-component updates
- Update history tracking and audit log
- Downgrade prevention or enablement policies
- Hot-patch support for critical updates
- Update staging to persistent storage (eMMC, SSD)
- Firmware image signing and verification
- Version compatibility checking

**Required components:**
- Update image storage (active and backup partitions)
- Flash write protection and management
- Power failure recovery
- Update state machine persistence
- Integration with powermgr for safe update windows

---

## 3. IPMI Server (ipmisrv)

**Status:** Stub only (no implementation)
**Location:** `/service/ipmisrv/`
**Severity:** High (legacy compatibility)

Currently only logs start/stop messages. No IPMI protocol implementation.

**Missing implementations:**
- IPMI v2.0 protocol handler
- LAN interface support (UDP port 623)
- Serial over LAN (SOL) transport
- Session management and authentication
- User authentication (credentials from usermgr)
- IPMI command parsing and routing

**Mandatory command sets (per IPMI v2.0 spec):**

1. **Chassis Commands:**
   - Get Chassis Status
   - Chassis Control (power on/off/reset/identify)
   - Set/Get Chassis Capabilities
   - Set/Get Chassis Power Restore Policy
   - Set/Get Front Panel Button Enables
   - Set/Get Restart Cause

2. **Sensor Commands:**
   - Get Sensor Reading
   - Set Sensor Threshold
   - Get Sensor Threshold
   - Get Sensor Event Enable
   - Set Sensor Event Enable
   - Rearm Sensor Events

3. **Event/Logging Commands:**
   - Get SEL (System Event Log) Entry
   - Add SEL Entry
   - Clear SEL
   - Get SEL Info
   - Get SEL Allocation Info

4. **Device Commands:**
   - Get Device ID
   - Warm Reset
   - Cold Reset
   - Diag Reset

5. **Message/Session Commands:**
   - Get Session Challenge
   - Activate Session
   - Close Session
   - Set Session Privilege Level
   - Get Channel Authentication Capabilities

6. **User Commands:**
   - Get User Access
   - Set User Access
   - Set User Password
   - Get User Name
   - Set User Name

7. **Network Commands:**
   - Get LAN Configuration Parameters
   - Set LAN Configuration Parameter

**Integration requirements:**
- Bridge IPMI operations to internal services:
  - Chassis commands → statemgr + powermgr
  - Sensor commands → sensormon
  - User commands → usermgr
  - Event logging → telemetry/events
- Avoid duplicating logic; use same handlers as REST API

---

## 4. Redfish API Layer

**Status:** Not implemented
**Location:** Not yet created (will be in service/)
**Severity:** High (industry standard)

No Redfish protocol support. Roadmap mentions v1 implementation in "Next" phase.

**Missing implementations:**
- Redfish API endpoint server
- Service root documentation
- OpenAPI/Swagger schema generation
- Request routing to internal services

**Scope for Redfish v1:**

1. **Core Resources:**
   - `/redfish/v1/` - Service Root
   - `/redfish/v1/Chassis/` - Chassis collection and individual resources
   - `/redfish/v1/Systems/` - Systems collection and individual resources
   - `/redfish/v1/Managers/` - Manager (BMC) resources

2. **Power/Thermal:**
   - `/redfish/v1/Chassis/{id}/Power` - Power supplies, voltage/current sensors
   - `/redfish/v1/Chassis/{id}/Thermal` - Temperature sensors, fan control

3. **Users/Security:**
   - `/redfish/v1/AccountService` - User management
   - `/redfish/v1/AccountService/Accounts/` - Individual accounts
   - `/redfish/v1/SessionService` - Session management

4. **Inventory:**
   - `/redfish/v1/Systems/{id}/Memory` - Memory modules
   - `/redfish/v1/Systems/{id}/Processors` - CPUs
   - `/redfish/v1/Chassis/{id}/NetworkAdapters` - Network interfaces

5. **Events:**
   - `/redfish/v1/EventService` - Event configuration
   - `/redfish/v1/EventDestinations` - Webhook subscriptions
   - `/redfish/v1/LogServices/` - Event logs

**Mapping from internal schema to Redfish:**
- schema.v1alpha1.Host → /redfish/v1/Systems/{id}
- schema.v1alpha1.Chassis → /redfish/v1/Chassis/{id}
- schema.v1alpha1.ManagementController → /redfish/v1/Managers/{id}
- schema.v1alpha1.Sensor → Power/Thermal subresources
- schema.v1alpha1.User → /redfish/v1/AccountService/Accounts/

---

## 5. Protobuf Schema Gaps

**Location:** `/schema/v1alpha1/`

### 5.1 Missing Service Definitions

The following protobuf messages exist but have no corresponding service definitions:

- `InventoryService` - Need RPC definitions for asset management
- `SecurityService` - Need security policy and audit log operations
- `UpdateService` - Need firmware/software update RPC operations
- `ConsoleService` - Need serial console/SOL RPC operations
- `KVMService` - Need keyboard/video/mouse session RPC operations

### 5.2 Incomplete Message Types

1. **Firmware Updates:**
   - Missing: `UpdateRequest`, `UpdateResponse`, `UpdateProgress`, `UpdateStatus`, `RollbackRequest`
   - Location: schema needs new file `firmware_update.proto`

2. **Console/SOL:**
   - Missing: `ConsoleSession`, `ConsoleInput`, `ConsoleOutput`, `TerminalConfig`
   - Location: schema needs new file `console.proto`

3. **KVM Sessions:**
   - Missing: `KVMSession`, `VideoStream`, `MouseEvent`, `KeyboardInput`, `ClipboardData`
   - Location: schema needs new file `kvm_session.proto`

4. **Security Policies:**
   - Missing: `SecurityPolicy`, `AccessControl`, `AuditLog`, `CertificateInfo`, `TLSConfig`
   - Location: schema needs new file `security.proto`

5. **Events and Alerts:**
   - Missing: detailed event schema, alert rules, notification preferences
   - Location: current thermal.proto has limited EventInfo; needs expansion in separate `events.proto`

6. **Redfish Compatibility Objects:**
   - Missing: Redfish-specific response wrappers and OEM extensions
   - Location: schema needs new file `redfish_compat.proto`

### 5.3 Enum Gaps

- Missing power state enums for IPMI compatibility
- Missing sensor event severity levels
- Missing thermal control modes (manual vs. auto)
- Missing system reset types
- Missing certificate types and formats

---

## 6. Missing Documentation

### 6.1 Service Documentation

The following services have **no docs in docs/ directory**:

1. **`docs/consolesrv.md`** - Serial-over-LAN service
2. **`docs/inventorymgr.md`** - Hardware inventory management
3. **`docs/ipmisrv.md`** - IPMI server protocol
4. **`docs/updatemgr.md`** - Firmware update manager
5. **`docs/usermgr.md`** - User and account management
6. **`docs/securitymgr.md`** - Security policies and audit
7. **`docs/redfish.md`** - Redfish API compatibility layer (when implemented)

**Expected content for each:**
- Service architecture and dependencies
- Configuration options and defaults
- IPC message subjects and schemas
- Error handling and recovery
- Integration examples
- Performance characteristics
- Resource consumption
- Troubleshooting guide

### 6.2 Package Documentation Gaps

The following pkg/ packages have doc.go files but limited detail:

- **pkg/cert/** - TLS and X.509 certificate handling
- **pkg/kvm/** - Video capture, USB gadget, VNC protocol
- **pkg/usb/** - USB gadget control and HID emulation
- **pkg/thermal/** - Thermal zone configuration and control
- **pkg/hwmon/** - Hardware monitoring device interface

Each should document:
- Use cases and when to use
- Configuration patterns
- Common errors and recovery
- Platform-specific notes
- Performance implications

### 6.3 Procedural Documentation

Missing guides:
- **Upgrade and downgrade procedures** - How to safely update firmware with rollback
- **User management workflows** - LDAP sync, 2FA setup, password rotation
- **Security hardening guide** - TLS configuration, firewall rules, audit log setup
- **Debugging guide** - Service logs, metrics, tracing, protocol capture
- **Performance tuning** - Resource limits, thermal profiles, network optimization
- **Disaster recovery** - Factory reset, data backup/restore, corrupt filesystem recovery
- **IPMI configuration** - LAN interface setup, command filtering, session limits
- **Redfish feature matrix** - What endpoints are supported, what's planned

---

## 7. Hardware Integration Gaps

**Location:** `docs/roadmap.md` Platform enablement section + targets/

### 7.1 Platform Support

Currently supported targets:
- `/targets/mainboards/mock/` - Mock/simulation target
- `/targets/mainboards/asus/iec/` - ASUS IEC platform (partial)

**Missing platform definitions for common servers:**
- Dell PowerEdge (iDRAC integration pattern)
- Supermicro X11 and X12 series
- QEMU KVM virtual BMC
- OpenPower systems
- Arm Neoverse platforms

### 7.2 GPIO Integration Gaps

**Missing per docs/roadmap.md:**

For each platform, need:
- Power control GPIO line (active high/low)
- Reset GPIO line (active high/low)
- Identify/beacon GPIO line
- Power good/supply status GPIO lines
- Thermal alert GPIO lines
- Front panel button mapping (power, reset, ID)

**Action items:**
- Document GPIO line mapping for ASUS IEC target
- Create platform definition for new targets
- Validate debounce characteristics per platform

### 7.3 I2C/PMBus Integration Gaps

**Missing per docs/roadmap.md:**

For each platform:
- I2C bus topology mapping
- Bus multiplexer configuration
- Device address enumeration
- PMBus device voltage rail mapping
- Scaling coefficients for power/current/voltage conversion
- Threshold configuration (under/over voltage, current limits)

**Current status:**
- No documented I2C bus topology for any target
- No PMBus voltage rail scaling coefficients
- Limited sensor threshold configuration

**Action items:**
- Define I2C bus structure for mock platform
- Add voltage rail mapping to powermgr config
- Implement PMBus coefficient parsing
- Create validation tests for power readings

### 7.4 Thermal Integration Gaps

**Missing per docs/roadmap.md:**

For each platform:
- Thermal zone definitions
- Sensor to zone mapping
- PID loop defaults (Kp, Ki, Kd, setpoint)
- Fan speed curve configuration
- Thermal protection thresholds (warning, critical, shutdown)
- Cooling mode policies (auto, manual)

**Current status:**
- Mock platform has no thermal zones
- No thermal protection (forced shutdown at critical temperature)

**Action items:**
- Add thermal zone definitions to all targets
- Document PID tuning process
- Implement thermal protection shutdown
- Create thermal stress tests

### 7.5 Sensor Integration Gaps

**Missing per docs/roadmap.md:**

For each platform:
- hwmon device mappings
- Sensor name standardization
- Threshold configuration (normal, warning, critical)
- Scaling and unit conversion

**Unsupported sensor types:**
- Some exotic PSU sensors
- Battery status (for UPS integration)
- Brake/cooling system sensors (for vehicle/cabinet cooling)
- Humidity sensors
- Air quality sensors

**Action items:**
- Enumerate hwmon devices on each target
- Create sensor threshold baseline profiles
- Implement missing sensor type handlers

### 7.6 Watchdog Integration

**Status:** Not implemented in any service

**Missing:**
- Watchdog device discovery (/dev/watchdog*)
- Watchdog timeout configuration
- Service heartbeat mechanism to pet watchdog
- Recovery procedures on watchdog timeout
- Graceful shutdown handling

**Action items:**
- Design watchdog integration with operator
- Implement watchdog device control in pkg/
- Add recovery policies to targets

---

## 8. Web UI Feature Gaps

**Location:** `/webui/`

### 8.1 Implemented Pages

- `/` or dashboard - Status overview (minimal)
- `/login` - Authentication
- `/demo` - Demo/test page
- `/kvm` - KVM viewer placeholder

### 8.2 Missing Pages

1. **Power Management Dashboard**
   - Current: Not implemented
   - Expected: Power consumption, power supply status, power rail voltages
   - Backend: powermgr

2. **Thermal Management Dashboard**
   - Current: Not implemented
   - Expected: Fan speed, temperature trends, thermal zone control
   - Backend: thermalmgr

3. **Sensors & Monitoring**
   - Current: Not implemented
   - Expected: Sensor readings, threshold configuration, alarm state
   - Backend: sensormon

4. **User Management**
   - Current: Not implemented
   - Expected: Create, delete, modify users; password resets; role assignment
   - Backend: usermgr

5. **Inventory & System Information**
   - Current: Minimal
   - Expected: Asset details, firmware versions, hardware configuration
   - Backend: inventorymgr

6. **Event Log Viewer**
   - Current: Not implemented
   - Expected: System events, alarms, audit trail with filtering
   - Backend: telemetry

7. **Update Manager UI**
   - Current: Not implemented
   - Expected: Check for updates, stage/apply updates, rollback interface
   - Backend: updatemgr

8. **KVM Console** (video + HID)
   - Current: Route stub only
   - Expected: Full browser-based remote video and keyboard/mouse
   - Backend: kvmsrv

9. **Serial Console (SOL)**
   - Current: Not implemented
   - Expected: Browser terminal for host serial console
   - Backend: consolesrv

10. **Settings & Configuration**
    - Current: Not implemented
    - Expected: Network config, TLS certificates, user policies, log retention
    - Backend: multiple services

11. **Audit Log & Security**
    - Current: Not implemented
    - Expected: User session tracking, failed login attempts, security events
    - Backend: securitymgr

12. **Role-Based Dashboard Views**
    - Current: Single admin view
    - Expected: Operator view (read power, state, sensors), viewer view (read-only)
    - Backend: websrv authorization

### 8.3 Missing UI Components

- Modal dialogs for confirmations (power actions, user deletion)
- Data tables with sorting, filtering, pagination
- Real-time data streaming for live sensor values
- Charts/graphs for trend analysis (temperature, power)
- Terminal emulation component for SOL
- Video viewer component for KVM
- File upload for firmware images
- Network-aware loading indicators
- Error messages with action suggestions
- Toast notifications for background operations
- Dark mode support
- Mobile-responsive design
- Accessibility features (ARIA labels, keyboard navigation)

### 8.4 Missing Frontend Logic

- Session token refresh and auto-logout
- Real-time WebSocket subscriptions for sensor updates
- Request retry logic with exponential backoff
- Form validation before submission
- Optimistic UI updates
- Offline detection and reconnection
- User preference persistence (theme, column visibility)
- Breadcrumb navigation
- Context menus for device actions
- Drag-and-drop for reordering (e.g., thermal zones)
- Search/filter across large lists
- Export functionality (CSV, JSON)

---

## 9. API Handler Implementation Gaps

**Location:** `/service/websrv/handlers.go`

### 9.1 System Service RPCs (29 total defined in schema)

Current handler implementation size: ~828 lines

**Status of implementations:**
- Most handlers exist but many delegate to services that return mock responses
- usermgr endpoints return mock data
- inventorymgr endpoints return mock data
- Asset management incomplete
- Thermal configuration partially implemented
- Sensor reading works (delegates to sensormon)

**Missing request validation:**
- User creation doesn't validate password strength
- No field mask support for partial updates
- Missing boundary checks on numeric inputs
- No enum validation for some fields

### 9.2 Authentication & Session Handlers

**Status:** Partially implemented in websrv

**Missing:**
- Session token generation and validation
- Bearer token support for API clients
- Token refresh mechanism
- Session timeout enforcement
- Concurrent session limits per user
- IP address whitelisting for sessions
- Device fingerprinting for session binding
- Multi-factor authentication enforcement
- Password reset token generation and validation

### 9.3 Error Response Standardization

**Status:** Basic error responses implemented

**Missing:**
- Structured error codes (e.g., USER_ALREADY_EXISTS)
- Error detail messages with actionable suggestions
- Localization of error messages
- Error categorization (client error vs. server error vs. retry-able)
- Error context (affected resource, related entities)
- Stack trace details in debug mode only

---

## 10. Test Coverage Gaps

**Current status:** 0 test files in codebase

**Missing test suites:**

### 10.1 Service Unit Tests

1. **statemgr tests:**
   - Host/chassis/BMC state transitions
   - Invalid state transition rejection
   - Concurrent state change handling
   - Event generation on state change

2. **powermgr tests:**
   - Power sequencing (boot sequence timing)
   - Power rail voltage monitoring
   - Over-current protection
   - Graceful shutdown on power loss
   - Power state persistence across restart

3. **thermalmgr tests:**
   - PID loop convergence
   - Fan speed ramping
   - Thermal protection shutdown
   - Hysteresis enforcement
   - Zone isolation

4. **sensormon tests:**
   - Sensor reading accuracy
   - Threshold violation detection
   - Sensor fail-over
   - Polling frequency tuning
   - Bad reading filtering

5. **usermgr tests:**
   - User creation/deletion/modification
   - Password hashing and verification
   - Account lockout after failed attempts
   - Password expiration
   - LDAP/AD user sync

6. **ledmgr tests:**
   - LED pattern control
   - Concurrent pattern updates
   - LED failure handling
   - Pattern timing accuracy

7. **websrv tests:**
   - HTTP request routing
   - TLS handshake
   - REST transcoding from protobuf
   - JSON/protobuf marshaling
   - Error response format

8. **inventorymgr tests:**
   - Asset discovery
   - Asset metadata persistence
   - Serial number validation
   - Part number resolution

9. **operator tests:**
   - Service startup order
   - Service shutdown grace period
   - Service crash detection and restart
   - Graceful shutdown with in-flight requests

### 10.2 Integration Tests

- Multi-service workflows (power state + LED indication)
- IPC message flow through NATS
- Cascading failures (e.g., sensor read fails during power transition)
- Load testing (concurrent API requests)
- Long-running stability tests
- Upgrade/downgrade scenarios

### 10.3 API Contract Tests

- ConnectRPC/REST endpoint availability
- Request/response schema validation
- Backward compatibility across versions
- Rate limiting enforcement
- Authentication/authorization on all endpoints

### 10.4 Hardware Platform Tests

- GPIO control and state reading
- I2C device discovery and communication
- hwmon sensor polling
- PMBus voltage rail reading
- Thermal zone control

### 10.5 E2E Tests

- User login and session lifecycle
- Power state changes with observability
- Firmware update with rollback
- KVM console connection
- Serial console I/O
- Multi-user concurrent access

---

## 11. Security Features (Roadmap "Later" Phase)

**Location:** Scattered across multiple services and websrv

### 11.1 Authentication & Authorization

**Current:** Basic session support in websrv

**Missing:**
- Multi-factor authentication (TOTP, U2F/WebAuthn, FIDO2)
- Single sign-on (SSO) with LDAP/AD/SAML
- OAuth2/OpenID Connect integration
- Service-to-service authentication (mTLS)
- API key management for programmatic access
- Privilege escalation audit trail
- Time-based access restrictions
- Geolocation-based access control

### 11.2 Data Protection

**Missing:**
- Secrets encryption at rest (encrypted config files)
- Secrets rotation policies
- Sensitive field redaction in logs
- Database encryption (if using persistent storage)
- Secure password reset process (email verification)
- Temporary credential generation and revocation

### 11.3 Audit & Compliance

**Missing:**
- Comprehensive audit logging for all privileged operations
- Audit log integrity (tamper-proof, signed entries)
- Audit log retention policies
- Compliance report generation (SOC2, HIPAA, PCI-DSS)
- Event correlation and anomaly detection
- User activity tracking (login/logout/password changes)
- Resource access logging (who accessed what, when)

### 11.4 Certificate Management

**Missing (in securitymgr):**
- Automatic TLS certificate generation
- Self-signed certificate handling for development
- ACME protocol support for production (Let's Encrypt)
- Certificate expiration monitoring and alerts
- Certificate revocation list (CRL) support
- Certificate pinning for inter-service communication
- Client certificate authentication

### 11.5 Network Security

**Missing:**
- TLS 1.3 enforcement (1.2 fallback for older clients)
- Cipher suite hardening (disable weak ciphers)
- Perfect Forward Secrecy (PFS) enforcement
- HSTS (HTTP Strict Transport Security) headers
- CORS policy configuration
- Rate limiting per IP/user/API key
- DDoS protection (SYN cookies, connection limits)
- Request size limits

### 11.6 Key Management

**Missing:**
- Key derivation functions (PBKDF2, scrypt, argon2)
- Hardware security module (HSM) integration
- Key escrow and recovery procedures
- Cryptographic agility (algorithm migration)
- Random number generator seeding

---

## 12. Observability & Debugging Gaps

**Location:** `service/telemetry/` and integrated across services

### 12.1 Metrics (OpenTelemetry)

**Current:** Telemetry service exists with basic setup

**Missing:**
- Service-level metrics (request latency, error rate, throughput)
- Resource metrics (CPU, memory, disk I/O, network)
- Business metrics (user count, active sessions, power state changes)
- Custom metrics for domain logic (thermal loop cycles, sensor polls, state transitions)
- Metrics dashboards (Prometheus + Grafana reference)
- Metrics alerting rules (SLO-aligned)
- Cardinality controls (label limits to prevent explosion)

### 12.2 Distributed Tracing

**Current:** Basic tracing setup in telemetry

**Missing:**
- Trace context propagation through NATS messages
- Trace sampling strategies
- Trace export to Jaeger/Zipkin
- Per-service trace attribute standard
- Critical path tracing for slow requests
- Trace sampling decision propagation

### 12.3 Logging

**Current:** Basic structured logging with slog

**Missing:**
- Log level configuration per service
- Log output rotation and retention
- Centralized log aggregation support (ELK, Loki)
- Sensitive data redaction (passwords, API keys)
- Correlation IDs for request tracing
- Log sampling for high-volume services
- Contextual logging (user ID, session ID, trace ID)

### 12.4 Debugging Features

**Missing:**
- Service health check endpoints (/healthz, /readyz)
- On-demand diagnostics bundle (config snapshot, recent logs, metrics)
- Protocol capture (tcpdump integration for network debugging)
- NATS message inspection tools
- Service dependency visualization
- Slow query logging
- Memory profiling support (pprof)
- CPU profiling support
- Goroutine leak detection
- Panic recovery with stack traces

### 12.5 Documentation

**Missing:**
- Troubleshooting guide (symptoms → root causes)
- Common error codes and resolutions
- Performance tuning guide
- Resource consumption baseline
- Metric interpretation guide
- Alert response playbooks

---

## 13. Performance & Scalability Gaps

### 13.1 IPC Optimization

**Current:** NATS JetStream in-process

**Missing per roadmap:**
- Backpressure handling for high-frequency sensor polling
- Message batching for bulk operations
- Connection pooling tuning
- Retention policy configuration for event streams
- Subject-based filtering optimization

**Action items:**
- Profile message throughput under load
- Optimize sensor polling frequency
- Implement batching for bulk user updates
- Set retention policies for event streams

### 13.2 Web Server Optimization

**Missing:**
- QUIC/HTTP3 support (mentioned in roadmap)
- Connection multiplexing optimization
- Efficient streaming for KVM and SOL
- Response compression (gzip, brotli)
- Caching strategy for static content
- Request pipelining
- Connection limits per IP/user
- Memory usage tuning

### 13.3 Service Resource Limits

**Missing:**
- Memory caps per service
- CPU budget enforcement
- Goroutine limits
- File descriptor limits
- Connection limits
- Request queue limits

**Action items:**
- Profile each service memory usage baseline
- Set conservative limits
- Add OOM recovery procedures
- Monitor limit violations

### 13.4 Storage Efficiency

**Missing:**
- Database schema optimization (if using persistent storage)
- Index creation strategy
- Query optimization
- Vacuum/defrag procedures
- Backup and recovery performance
- Compression for archived logs

---

## 14. Platform-Specific TODOs

**From docs/roadmap.md platform enablement section:**

### 14.1 Kernel & Device Tree (non-userspace)

- GPIO pinmux configuration per platform
- I2C bus muxing for multi-board systems
- HWMON driver configuration
- Watchdog device enable/configuration
- Serial device enable/baudrate
- DTB overlays for platform customization
- Kernel command-line parameters

### 14.2 udev Rules

- Persistent device naming for serial devices
- Device group assignment for unprivileged access
- Hotplug device detection and notification
- Permission configuration per device

### 14.3 Rootfs Builder (dagger/)

**Status:** Directory exists but empty per README

**Missing:**
- Dagger pipeline definition
- Base image selection (distroless, Alpine, Debian)
- u-bmc binary compilation
- Dependency fetching and pinning
- Image signing key management
- SBOMs generation
- A/B partition layout creation
- Image verification (checksums, signatures)
- Docker/OCI image export
- Raw image export (for SD card or eMMC flashing)

---

## 15. Compatibility Layers

### 15.1 Redfish to Internal Schema Mapping

**Status:** Not implemented

**Missing:** Translation layer converting:
- `/redfish/v1/Systems/{id}` ← → `schema.v1alpha1.Host`
- `/redfish/v1/Chassis/{id}` ← → `schema.v1alpha1.Chassis`
- `/redfish/v1/Managers/{id}` ← → `schema.v1alpha1.ManagementController`
- Redfish power states → internal state enums
- Redfish thermal models → internal thermal zones

### 15.2 IPMI to Internal Schema Mapping

**Status:** Not implemented (ipmisrv is stub)

**Missing:** Translation layer converting:
- IPMI chassis commands → powermgr + statemgr
- IPMI sensor commands → sensormon
- IPMI user commands → usermgr
- IPMI event log → telemetry events
- IPMI session → websrv session
- IPMI privilege level → RBAC roles

### 15.3 REST API Consistency

**Status:** Partially implemented via protobuf HTTP annotations

**Missing:**
- Consistent error response format across all endpoints
- Content negotiation (JSON vs protobuf vs Redfish)
- Consistent pagination scheme
- Field mask filtering on all list operations
- Consistent filtering query syntax
- Consistent sorting parameters

---

## 16. Data Model & Persistence Gaps

### 16.1 User Data Storage

**Current:** Mock responses only

**Missing:**
- User database schema
- Password hash storage
- User metadata (full name, email, departments)
- User preferences (theme, language)
- Session token storage
- Failed login attempt history
- User activity audit trail

**Options:** 
- SQLite for simplicity
- PostgreSQL for scalability
- File-based JSON for minimal dependencies
- In-memory cache with optional persistence

### 16.2 Inventory Data Storage

**Current:** Mock responses only

**Missing:**
- Asset information persistence
- Component serial/part number database
- FRU data cache
- Hardware discovery cache
- Firmware version history

### 16.3 Configuration Persistence

**Current:** Config files in YAML/TOML

**Missing:**
- Runtime configuration updates without restart
- Configuration versioning
- Configuration backup/restore
- Configuration schema validation
- Configuration migration for version upgrades

### 16.4 Event/Log Storage

**Current:** In-memory only

**Missing:**
- Event log persistence (file or database)
- Log rotation policies
- Log compression
- Indexed log search
- Log archival

---

## 17. WebSocket & Streaming Gaps

### 17.1 Real-Time Sensor Updates

**Status:** Not implemented

**Missing:**
- WebSocket connection for live sensor subscriptions
- Server-side filtering (only subscribe to sensors of interest)
- Rate limiting of updates
- Backpressure handling for slow clients
- Reconnection logic with state recovery
- Delta updates (only changed values)

### 17.2 KVM Video Stream

**Status:** Partially implemented in kvmsrv (video capture exists)

**Missing:**
- WebSocket transport for video frames
- H.264 or VP9 video codec support (for bandwidth efficiency)
- Adaptive bitrate based on network conditions
- Client-side video playback
- Mouse event injection WebSocket handler
- Keyboard event injection WebSocket handler
- Clipboard synchronization (if supported)

### 17.3 Serial Console Stream

**Status:** Not implemented in consolesrv

**Missing:**
- WebSocket transport for console I/O
- Terminal emulation in browser (xterm.js or similar)
- Scroll buffer for history
- Search in history
- Session recording
- Audit logging with optional redaction

### 17.4 Event Stream Subscription

**Status:** Not implemented

**Missing:**
- WebSocket subscription API
- Event filtering (by type, severity, component)
- Event replay for connected clients
- Event deduplication
- Client-side event buffering on disconnect

---

## 18. CLI Tool Gaps

### 18.1 Missing Command-Line Tools

**Current:** No CLI tools in repository

**Expected tools:**
- `ubmc-ctl system` - Query and control system state
- `ubmc-ctl power` - Power state control
- `ubmc-ctl sensor` - Sensor readings and thresholds
- `ubmc-ctl user` - User management (add, delete, modify)
- `ubmc-ctl firmware` - Firmware image staging and update
- `ubmc-ctl network` - Network configuration
- `ubmc-ctl console` - Serial console access
- `ubmc-ctl kvm` - KVM session management
- `ubmc-ctl logs` - Event log queries
- `ubmc-ctl health` - System health check

**Features needed:**
- Scripting support (return codes, structured output)
- Configuration file support for connection parameters
- Batch operations
- Output formatting (JSON, YAML, table)
- Progress indicators for long operations

---

## 19. Configuration & Environment Gaps

### 19.1 Service Configuration Validation

**Missing:**
- JSON/YAML schema validation
- Configuration migration for version upgrades
- Configuration documentation generation
- Default value consistency
- Environment variable override support

### 19.2 Multi-Environment Support

**Missing:**
- Development configuration (localhost, self-signed certs, verbose logging)
- Staging configuration (realistic but non-production)
- Production configuration (hardened, optimized)
- Configuration profiles per hardware target

### 19.3 Feature Flags

**Missing:**
- Enable/disable services at runtime
- Enable/disable API endpoints
- Beta feature gating
- Graceful degradation when services unavailable

---

## 20. Related Ecosystem & Integration

### 20.1 BMC Simulation/Testing

**Current:** Mock target exists

**Missing:**
- Integration with QEMU/KVM for virtual BMC testing
- Simulator mode for development
- Fault injection framework
- Chaos testing support
- Hardware-in-the-loop simulation

### 20.2 Container & Orchestration

**Missing:**
- Docker/OCI image definition
- Kubernetes operator (if needed)
- Helm charts for deployment
- Container security scanning

### 20.3 CI/CD Integration

**Missing:**
- GitHub Actions workflows for tests
- Automated security scanning (SAST, dependency check)
- Artifact signing and verification
- Release automation
- Version bump automation

### 20.4 Hardware Device Support Matrix

**Missing:**
- Documented list of supported:
  - CPU architectures (x86_64, ARM, RISC-V)
  - BMC chips (Aspeed AST2x00, Nuvoton, others)
  - Network interfaces
  - Storage controllers
  - PSU models
  - Temperature/current sensor chips

---

## Summary Table: Implementation Status

| Component | Category | Status | Priority | Est. Effort |
|-----------|----------|--------|----------|-------------|
| usermgr | Service | Mock/Partial | Critical | Large |
| inventorymgr | Service | Mock/Partial | High | Medium |
| consolesrv | Service | Stub | High | Large |
| updatemgr | Service | Stub | High | Large |
| securitymgr | Service | Stub | Critical | Large |
| ipmisrv | Service | Stub | High | Very Large |
| Redfish API | Compatibility | Not Started | High | Large |
| User documentation | Docs | Partial | High | Medium |
| WebUI pages | Frontend | Partial | Critical | Very Large |
| Test suite | QA | None | Critical | Very Large |
| Thermal integration | Hardware | Partial | Medium | Medium |
| I2C/PMBus | Hardware | Partial | High | Medium |
| GPIO mapping | Hardware | Partial | High | Small |
| Watchdog support | Hardware | Missing | Medium | Small |
| TLS/certs | Security | Partial | Critical | Medium |
| Audit logging | Security | Missing | High | Medium |
| Session mgmt | Security | Basic | High | Small |
| MFA support | Security | Missing | Medium | Medium |
| Metrics/telemetry | Observability | Basic | Medium | Medium |
| Distributed tracing | Observability | Basic | Medium | Small |
| Health checks | Observability | Missing | Medium | Small |
| WebSocket streaming | API | Partial | High | Large |
| Request validation | API | Partial | Medium | Small |
| Error handling | API | Basic | Medium | Small |

---

## Contribution Guidelines

When implementing items from this document:

1. **Update this file** - Mark completed items, move to appendix if appropriate
2. **Add tests** - Unit, integration, and E2E tests for new features
3. **Document** - Add/update docs/ files and package comments
4. **Validate** - Test on actual hardware targets when possible
5. **Reference** - Link to this document in commit messages
6. **Clean up** - Remove TODOs from code; consolidate in this document

---

## Appendix: Completed Items

(This section will grow as items are completed)

- Service startup and supervision (operator) ✓
- Embedded NATS IPC ✓
- Basic ConnectRPC/REST API gateway (websrv) ✓
- System/host/chassis state machines (statemgr) ✓
- Power control sequencing (powermgr) ✓
- Thermal zone management (thermalmgr) ✓
- Sensor monitoring (sensormon) ✓
- LED control (ledmgr) ✓
- KVM video capture and VNC server (kvmsrv) ✓
- Basic Web UI dashboard ✓
- Schema definition for core services ✓
- Documentation for core services (statemgr, powermgr, thermalmgr, sensormon, ledmgr) ✓

---

**Document Status:** Living document, updated as implementation progresses
**Maintainer:** u-bmc development team
**Last Review:** 2025-10-31
