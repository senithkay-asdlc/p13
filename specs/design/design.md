---
skillsApplied:
  - high-level-architecture
  - go
  - openapi-conventions
---

# Design: Hello World API

## 1. Overview

The system is a single, minimal HTTP API that returns a greeting message,
optionally customized by a supplied name, plus a health-check endpoint for
liveness monitoring. It is stateless, requires no authentication, and is
deployed as one standalone containerized service.

## 2. Components

- **greeting-api** — `service` (Go). Owns the public greeting endpoint and
the liveness health endpoint. No persistence, no auth, no dependencies on
other components.

## 3. Capabilities

### greeting-api

- **Greeting** — respond to `GET` requests with a JSON greeting message,
defaulting to `"Hello, World!"` (FR-1).
- **Named greeting** — accept an optional `name` query parameter and include
it in the greeting message when supplied (FR-2).
- **Health check** — expose a liveness endpoint returning HTTP 200 when the
service is healthy (FR-3, NFR-3).

## 4. Data model

No persistent entities. The response is a transient value object:

- **Greeting** — `message: string`.

## 5. Roles & access

No roles or authentication. The greeting endpoint is public and unauthenticated
(Constraints §6).

## 6. Interactions

None — `greeting-api` is a single, self-contained component with no
component-to-component calls and no external integrations.

## 7. Data flow

1. A client sends `GET /greeting[?name=...]`.
2. `greeting-api` builds the greeting message — using the supplied `name` if
present, otherwise the default — and returns HTTP 200 with a JSON body.
3. Orchestration/monitoring tooling periodically calls `GET /health` and
receives HTTP 200 while the service is running.
