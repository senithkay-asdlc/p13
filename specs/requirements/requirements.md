# Requirements: Hello World API

## 1. Overview

This project delivers a simple "Hello World" HTTP API. It exists as a minimal,
demonstrative backend service that returns a friendly greeting message,
suitable as a starting point for further development or as a smoke-test
service to validate the platform's build/deploy pipeline.

## 2. Goals

- Provide a single, publicly reachable API endpoint that returns a greeting.
- Keep the service minimal, reliable, and easy to operate.
- Follow the platform's standard conventions for service health and
  observability.

## 3. Non-Goals

- No persistence or data storage is required.
- No user authentication or authorization is required.
- No user interface (web app) is required; this is an API-only project.

## 4. Functional Requirements

### FR-1: Greeting Endpoint

- The system SHALL expose an HTTP endpoint that returns a greeting message.
- WHEN a client sends a request to the greeting endpoint, THE system SHALL
  respond with HTTP 200 and a JSON body containing a greeting message (e.g.
  `{"message": "Hello, World!"}`).
- The endpoint SHALL be readable via a simple `GET` request and SHALL require
  no request body.

### FR-2: Optional Name Parameter

- WHERE a client supplies an optional name (e.g. via a query parameter named
  `name`), THE system SHALL include that name in the greeting message (e.g.
  `{"message": "Hello, Alice!"}`).
- IF no name is supplied, THEN THE system SHALL default to a generic greeting
  (e.g. `"Hello, World!"`).

### FR-3: Health Check

- The system SHALL expose a health-check endpoint suitable for liveness
  monitoring, returning HTTP 200 when the service is healthy.

## 5. Non-Functional Requirements

### NFR-1: Simplicity

- The implementation SHALL be as simple as possible, avoiding unnecessary
  dependencies, storage, or infrastructure.

### NFR-2: Availability

- The service SHOULD respond to the greeting endpoint within 200ms under
  normal operating conditions.

### NFR-3: Observability

- The service SHALL provide a health endpoint that can be used by
  orchestration/monitoring tooling to determine liveness.

### NFR-4: Portability

- The service SHALL be packaged so that it can be built and run consistently
  across environments (e.g. containerized).

## 6. Constraints

- The API SHALL be stateless — no data is persisted between requests.
- The API SHALL NOT require authentication for the greeting endpoint, since
  it serves only public, non-sensitive information.

## 7. Acceptance Criteria

- A `GET` request to the greeting endpoint returns HTTP 200 with a JSON body
  containing a `message` field.
- Supplying a `name` query parameter customizes the returned greeting.
- A `GET` request to the health endpoint returns HTTP 200 when the service is
  running.
- The service builds and runs successfully as a standalone deployable unit.
