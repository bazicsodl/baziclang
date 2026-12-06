# Reference Apps

This document defines which example applications are part of the Bazic alpha release gate and which remain experimental demos.

## Alpha-Gated Reference Apps

These are the examples that should keep building on the Go backend as part of the supported alpha workflow.

### 1) CLI App
- Path: `examples/apps/cli`
- Status: alpha-gated
- Purpose: demonstrate a small command-line binary using the stable stdlib core

### 2) Service App
- Path: `examples/apps/service`
- Status: alpha-gated
- Purpose: demonstrate a small HTTP/JSON service on the stable Go backend path

### 3) Web/WASM Demo
- Path: `examples/web`
- Status: alpha-gated experiment
- Purpose: demonstrate Go-backend wasm output for the documented web experiment path
- Note: this is part of the alpha build gate, but still belongs to the experimental web workload rather than the stable stdlib core

Reference UIs under `examples/web/apps`:
- `apps/dashboard`
- `apps/form`
- `apps/landing`
- `apps/admin`

## Experimental Demos

These examples are useful, but they are not part of the stable alpha contract and should not be treated as equal to the gated set above.

### Desktop App
- Path: `examples/apps/desktop`
- Status: experimental
- Reason: depends on `std/desktop`, which is outside the alpha stable core

### Auth Stack
- Path: `examples/apps/authstack`
- Status: experimental
- Reason: depends on `std/db`, `std/auth`, and `std/session`, which are experimental for alpha

### JWT Stack
- Path: `examples/apps/jwtstack`
- Status: experimental
- Reason: currently a handler/demo surface, not a complete standalone app with a `main` entrypoint

### Web Stack
- Path: `examples/apps/webstack`
- Status: experimental
- Reason: broader web-framework/demo surface beyond the alpha stable core promise

## Rule

If a reference app is alpha-gated, it should have:

- a documented purpose
- a working entrypoint
- a passing Go-backend build path

If it is experimental, it may still be useful, but it should not define the Bazic alpha support promise.
