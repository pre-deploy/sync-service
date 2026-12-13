# Architectural Context & Stabilization Roadmap

## 1. Strategic Goal

`sync-service` (REST + PostgreSQL) and `async-service` (Event-Driven + NATS JetStream) serve as reference implementations and modular donor templates, rather than standalone production business applications. Both repositories use the `User` domain entity as a concrete, end-to-end example.

The primary objective is not to expand domain business logic, but to:
1. Stabilize, clean up, and unify the codebase across both repositories.
2. Establish reusable architectural building blocks ("extension points") that can be easily migrated and composed into future hybrid microservices (combining synchronous HTTP/DB storage with asynchronous event publishing/consuming).

---

## 2. Core Architectural Principles for Hybridization

* **Contract-First Generation:** OpenAPI 3.0.3 (`oapi-codegen`) for REST and AsyncAPI 3.0.0 (`asyncapi-codegen`) for NATS JetStream, paired with `sqlc` for type-safe SQL and `goverter` for adapter-to-domain struct mapping.
* **Hexagonal / Ports & Adapters:** Strict dependency inversion. The domain layer owns models and port interfaces (`Storage`, `EventPublisher`) without importing transport or persistence packages.
* **Unified Lifecycle Management:** Every long-running component (HTTP server, NATS subscriber, background workers) must implement a common `Runner` interface (`Run(ctx context.Context) error`) managed via `errgroup.WithContext` and graceful signal shutdown (`SIGINT`/`SIGTERM`).
* **Modular Configuration:** Environment variables isolated by prefix (`HTTP_`, `DB_`, `ASYNC_NATS_`, `LOG_`) so modules can be combined into a single root `Config` without collisions.

---

## 3. Stabilization & Unification Roadmap

### Phase 1: Technical Debt & Prototype Cleanup

* **`sync-service` fixes:**
  * [ ] Clean up `schema.sql` and Atlas migrations (remove experimental `deleted`, `undeleted`, `reundeleted` columns).
  * [ ] Align pagination contracts across OpenAPI, `UserHandler`, and SQL queries (resolve `offset` vs. cursor `id > $1` mismatch).
  * [ ] Standardize error mapping in `GetUser` to use `toErrorResponse` consistently with other endpoints.
* **`async-service` fixes:**
  * [x] Remove the hardcoded demo `RegisterUser` call from `cmd/app/main.go`.
  * [x] Fail fast on startup if subscriber initialization returns an error instead of continuing execution.
  * [ ] Unify domain IDs and payload schemas with `sync-service` (`uuid.UUID` vs. integer IDs).

### Phase 2: Cross-Repository Standardization

* **Lifecycle & Entrypoint:**
  * [x] Align `cmd/app/main.go` structure with `errgroup.WithContext` and refactor `nats.Subscriber` to implement the `Runner` interface (`Run(ctx context.Context) error`) with graceful shutdown.
  * [x] Extract shared `Runner` interface to a reusable package (`pkg/lifecycle` or `internal/lifecycle`) for seamless composition in `hybrid-service`.
* **Object Mapping:**
  * [ ] Introduce `goverter` in `async-service` (`Domain <-> AsyncAPI`) to match the mapping pattern in `sync-service` (`DB <-> Domain <-> REST`).
* **Observability:**
  * [ ] Make `slog` log level and format configurable via `internal/config` (replacing hardcoded `slog.LevelWarn`).
  * [ ] Propagate `request_id`/`trace_id` across `context.Context`, HTTP middleware, and NATS headers.
* **Build & Release Tooling:**
  * [ ] Port `Makefile`, `.ko.yaml`, and `release-please-config.json` from `sync-service` to `async-service`.

### Phase 3: Reference Hybrid Patterns (Extension Points)

* **Transactional Outbox:**
  * [ ] Combine `sync-service` transactions (`ExecTx`) with `async-service` NATS publishing (`EventPublisher`) by introducing an `outbox` table and a background relay worker (`Runner`) to guarantee at-least-once event delivery.
* **Idempotent Consumer:**
  * [ ] Replace `fmt.Printf` stubs in `async-service` handlers with a reference idempotency check (tracking processed `event_ids`).

### Phase 4: Reference Testing Suite

* **Unit Tests:**
  * [ ] Add reference domain service tests using mocked ports (`Storage`, `EventPublisher`, and a `NoopPublisher` helper).
* **Integration Tests:**
  * [ ] Add a `testcontainers-go` template spinning up PostgreSQL and NATS JetStream to verify the end-to-end flow (`HTTP Request -> DB Commit -> NATS Event`).
