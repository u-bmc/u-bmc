# Frontend Development (TypeScript + SvelteKit)

Reference this file with: `@docs/llm-context/frontend.md`

This document covers WebUI development with SvelteKit, TypeScript, and ConnectRPC integration.

## Quick Start

**Prerequisites**:
- Node.js 18+ and pnpm
- Access to running u-bmc instance

**Development**:
```bash
cd webui
pnpm install
pnpm dev         # Start dev server
pnpm check       # Type checking
pnpm lint        # ESLint + Prettier
```

## Project Structure

```
webui/
├── src/
│   ├── lib/           # Reusable components and utilities
│   │   ├── components/   # Svelte components
│   │   ├── gen/          # Generated protobuf + ConnectRPC code
│   │   ├── stores/       # Svelte stores
│   │   ├── utils/        # Utility functions
│   │   └── telemetry/    # OpenTelemetry integration
│   ├── routes/        # SvelteKit routes (file-based routing)
│   ├── app.html       # HTML template
│   └── app.css        # Global styles
├── static/            # Static assets (images, fonts, etc.)
├── package.json       # Dependencies and scripts
├── tsconfig.json      # TypeScript configuration
└── vite.config.js     # Vite build configuration
```

## Technology Stack

| Component | Purpose | Package |
|-----------|---------|---------|
| **SvelteKit** | Full-stack framework | `@sveltejs/kit` |
| **Svelte 5** | Reactive UI framework | `svelte` (with runes) |
| **TypeScript** | Type safety | `typescript` (strict mode) |
| **ConnectRPC** | API client | `@connectrpc/connect`, `@connectrpc/connect-web` |
| **Protobuf** | Type-safe API | Generated from `schema/v1alpha1/` |
| **Vite** | Build tool and dev server | `vite` |
| **OpenTelemetry** | Observability | `@opentelemetry/sdk-trace-web` |

## Development Commands

```bash
# Development server with hot reload
pnpm dev

# Type checking
pnpm check
pnpm check:watch  # Watch mode

# Linting and formatting
pnpm lint         # ESLint + Prettier check
pnpm format       # Format all files

# Testing
pnpm test         # Unit tests (Vitest) + E2E tests (Playwright)
pnpm test:unit    # Unit tests only
pnpm test:e2e     # E2E tests only

# Build for production
pnpm build
pnpm preview      # Preview production build
```

## ConnectRPC Integration

The WebUI uses ConnectRPC for type-safe API communication.

### Client Setup

```typescript
// lib/api/client.ts
import { createPromiseClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { PowerService } from "$lib/gen/v1alpha1/power_connect";

// Create transport
export const transport = createConnectTransport({
  baseUrl: "https://bmc.example.com/api",
  // Add authentication headers
  interceptors: [authInterceptor],
});

// Create typed clients
export const powerClient = createPromiseClient(PowerService, transport);
```

### Making API Calls

```typescript
<script lang="ts">
  import { powerClient } from "$lib/api/client";
  import type { PowerState } from "$lib/gen/v1alpha1/power_pb";

  let powerState = $state<PowerState | null>(null);
  let isLoading = $state(false);

  async function loadPowerState() {
    isLoading = true;
    try {
      const response = await powerClient.getPowerState({ target: "host" });
      powerState = response.state;
    } catch (err) {
      console.error("Failed to load power state:", err);
    } finally {
      isLoading = false;
    }
  }

  async function togglePower() {
    try {
      if (powerState === "ON") {
        await powerClient.powerOff({ target: "host" });
      } else {
        await powerClient.powerOn({ target: "host" });
      }
      await loadPowerState();
    } catch (err) {
      console.error("Power operation failed:", err);
    }
  }
</script>

<button onclick={togglePower} disabled={isLoading}>
  {isLoading ? "Loading..." : powerState === "ON" ? "Power Off" : "Power On"}
</button>
```

### Error Handling

```typescript
import { ConnectError, Code } from "@connectrpc/connect";

try {
  const response = await powerClient.powerOn({ target: "host" });
} catch (err) {
  if (err instanceof ConnectError) {
    switch (err.code) {
      case Code.NotFound:
        console.log("Host not found");
        break;
      case Code.InvalidArgument:
        console.log("Invalid request:", err.message);
        break;
      case Code.PermissionDenied:
        console.log("Access denied");
        break;
      default:
        console.log("Unexpected error:", err.message);
    }
  }
}
```

## Svelte 5 Patterns

The WebUI uses Svelte 5 with runes for reactivity.

### Reactive State

```typescript
<script lang="ts">
  import type { Sensor } from "$lib/gen/v1alpha1/sensor_pb";

  // Reactive state
  let sensors = $state<Sensor[]>([]);
  let selectedSensor = $state<Sensor | null>(null);
  let isLoading = $state(false);

  // Derived state
  let temperatureSensors = $derived(
    sensors.filter(s => s.type === "TEMPERATURE")
  );

  // Effects
  $effect(() => {
    console.log("Selected sensor:", selectedSensor?.name);
  });
</script>
```

### Component Props and Events

```typescript
<script lang="ts">
  import type { SensorReading } from "$lib/gen/v1alpha1/sensor_pb";

  // Props
  interface Props {
    sensor: SensorReading;
    showDetails?: boolean;
  }

  let { sensor, showDetails = false }: Props = $props();

  // Event handlers
  function handleClick() {
    console.log("Sensor clicked:", sensor.id);
  }
</script>

<div onclick={handleClick} class="sensor-card">
  <h3>{sensor.name}</h3>
  <p>{sensor.value}{sensor.unit}</p>
  {#if showDetails}
    <div class="details">
      <!-- Additional details -->
    </div>
  {/if}
</div>
```

### Stores

```typescript
// lib/stores/sensors.ts
import { writable, derived, type Readable } from "svelte/store";
import type { SensorReading } from "$lib/gen/v1alpha1/sensor_pb";

export const sensorReadings = writable<Map<string, SensorReading>>(new Map());

export const temperatureSensors: Readable<SensorReading[]> = derived(
  sensorReadings,
  ($readings) => Array.from($readings.values()).filter(
    s => s.type === "TEMPERATURE"
  )
);

// Usage in component
<script lang="ts">
  import { temperatureSensors } from "$lib/stores/sensors";
</script>

{#each $temperatureSensors as sensor}
  <div>{sensor.name}: {sensor.value}°C</div>
{/each}
```

## Code Style and Quality

### TypeScript Configuration

Strict mode enabled in `tsconfig.json`:

```json
{
  "compilerOptions": {
    "strict": true,
    "noUncheckedIndexedAccess": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noImplicitReturns": true
  }
}
```

### ESLint + Prettier

Enforced via `pnpm lint`:

```bash
# Check for issues
pnpm lint

# Auto-fix issues
pnpm format
```

### Naming Conventions

- **Components**: PascalCase (e.g., `SensorCard.svelte`)
- **Files**: kebab-case (e.g., `sensor-card.svelte`)
- **Utilities**: camelCase (e.g., `formatTemperature.ts`)
- **Types**: PascalCase (e.g., `SensorReading`)
- **Constants**: UPPER_SNAKE_CASE (e.g., `API_BASE_URL`)

### Import Organization

```typescript
// 1. Svelte imports
import { onMount } from "svelte";

// 2. Third-party imports
import { createPromiseClient } from "@connectrpc/connect";

// 3. Generated API imports
import type { Sensor } from "$lib/gen/v1alpha1/sensor_pb";

// 4. Local imports
import SensorCard from "$lib/components/SensorCard.svelte";
import { formatTemperature } from "$lib/utils/format";
```

## OpenTelemetry Integration

The WebUI includes OpenTelemetry instrumentation for observability.

### Configuration

```typescript
// lib/telemetry.ts
import { WebTracerProvider } from "@opentelemetry/sdk-trace-web";
import { getWebAutoInstrumentations } from "@opentelemetry/auto-instrumentations-web";
import { registerInstrumentations } from "@opentelemetry/instrumentation";

const provider = new WebTracerProvider({
  // Configure tracing
});

// Instrument fetch, XHR, user interactions
registerInstrumentations({
  instrumentations: [
    getWebAutoInstrumentations({
      "@opentelemetry/instrumentation-fetch": {
        propagateTraceHeaderCorsUrls: [/bmc\.example\.com/],
      },
    }),
  ],
});
```

### Custom Spans

```typescript
import { trace } from "@opentelemetry/api";

const tracer = trace.getTracer("webui");

async function loadSensorData() {
  const span = tracer.startSpan("load_sensor_data");
  try {
    const response = await sensorClient.listSensors({});
    span.setAttribute("sensor_count", response.sensors.length);
    return response.sensors;
  } catch (err) {
    span.recordException(err);
    throw err;
  } finally {
    span.end();
  }
}
```

## Routing

SvelteKit uses file-based routing:

```
src/routes/
├── +page.svelte           # Home page (/)
├── +layout.svelte         # Root layout
├── power/
│   └── +page.svelte       # Power page (/power)
├── sensors/
│   ├── +page.svelte       # Sensors list (/sensors)
│   └── [id]/
│       └── +page.svelte   # Sensor detail (/sensors/{id})
└── api/
    └── auth/
        └── +server.ts     # API endpoint (/api/auth)
```

### Page Data Loading

```typescript
// +page.ts
import type { PageLoad } from "./$types";
import { sensorClient } from "$lib/api/client";

export const load: PageLoad = async () => {
  const response = await sensorClient.listSensors({});
  return {
    sensors: response.sensors,
  };
};
```

```typescript
// +page.svelte
<script lang="ts">
  import type { PageData } from "./$types";

  let { data }: { data: PageData } = $props();
</script>

<h1>Sensors</h1>
{#each data.sensors as sensor}
  <div>{sensor.name}</div>
{/each}
```

## Authentication

### Token Storage

```typescript
// lib/auth.ts
import { writable } from "svelte/store";

export const authToken = writable<string | null>(
  typeof window !== "undefined" ? localStorage.getItem("authToken") : null
);

authToken.subscribe(value => {
  if (typeof window !== "undefined") {
    if (value) {
      localStorage.setItem("authToken", value);
    } else {
      localStorage.removeItem("authToken");
    }
  }
});
```

### Auth Interceptor

```typescript
// lib/api/auth-interceptor.ts
import { authToken } from "$lib/auth";
import { get } from "svelte/store";

export const authInterceptor = (next) => async (req) => {
  const token = get(authToken);
  if (token) {
    req.header.set("Authorization", `Bearer ${token}`);
  }
  return await next(req);
};
```

## Building for Production

```bash
# Build static site
pnpm build

# Output in build/
# Can be served with any static file server
```

### Production Configuration

```javascript
// vite.config.js
import { sveltekit } from "@sveltejs/kit/vite";

export default {
  plugins: [sveltekit()],
  build: {
    target: "esnext",
    minify: true,
  },
};
```

## Testing

### Unit Tests (Vitest)

```typescript
// lib/utils/format.test.ts
import { describe, it, expect } from "vitest";
import { formatTemperature } from "./format";

describe("formatTemperature", () => {
  it("formats celsius correctly", () => {
    expect(formatTemperature(25.5, "CELSIUS")).toBe("25.5°C");
  });

  it("formats fahrenheit correctly", () => {
    expect(formatTemperature(77.9, "FAHRENHEIT")).toBe("77.9°F");
  });
});
```

### E2E Tests (Playwright)

```typescript
// tests/power.spec.ts
import { test, expect } from "@playwright/test";

test("power control", async ({ page }) => {
  await page.goto("/power");

  // Check power state displayed
  await expect(page.locator(".power-state")).toBeVisible();

  // Click power button
  await page.click("button:has-text('Power On')");

  // Verify state changed
  await expect(page.locator(".power-state")).toHaveText("ON");
});
```

## Common Tasks

### Add a New Page

1. Create `src/routes/newpage/+page.svelte`
2. Add navigation link
3. Style with Tailwind/CSS

### Add a New API Client

1. Ensure protobuf schema exists in `schema/v1alpha1/`
2. Run `buf generate` in root
3. Import generated client from `$lib/gen/v1alpha1/`
4. Create client in `lib/api/client.ts`

### Add a New Component

1. Create `src/lib/components/NewComponent.svelte`
2. Export from `src/lib/index.ts` (optional)
3. Use in pages/layouts

### Update Generated Types

```bash
# In project root
buf generate

# Types update in webui/src/lib/gen/
```

## Debugging

### Browser DevTools

- Check Network tab for API requests
- Use React DevTools for component inspection
- Monitor Console for errors and logs

### Vite Dev Server

```bash
# Run with debug logging
DEBUG=vite:* pnpm dev
```

### OpenTelemetry

View traces in Jaeger or other OTLP-compatible backend.

## See Also

- **@docs/llm-context/api.md** - API design and ConnectRPC
- **@docs/llm-context/protobuf.md** - Protobuf schema
- **@docs/webui.md** - Detailed WebUI documentation
- **SvelteKit Docs**: https://kit.svelte.dev/
- **Svelte 5 Docs**: https://svelte-5-preview.vercel.app/
- **ConnectRPC Docs**: https://connectrpc.com/
