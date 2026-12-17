# booking-api

A REST API for reserving product stock for in-store pickup, built so that **stock is never oversold, even under heavy concurrent load**.

Customers reserve items, which holds the stock for a limited time. A reservation is then picked up or cancelled. If it is left untouched it expires, and a background worker returns the held stock. Each of these paths is built to be race-free and is proven by integration tests against a real PostgreSQL.

Built with Go, Gin, PostgreSQL 17 (pgx), and goose migrations.

## Features

- **Products**: create, get by id, list
- **Reservations**: create with a time-to-live, pick up, cancel
- **No overselling**: stock is decremented atomically in the database
- **Safe status transitions**: a reservation can leave `pending` exactly once
- **Expiry worker**: expires overdue reservations in batches and restocks them. Several instances can run at the same time without double-restocking.
- **Graceful shutdown**: the HTTP server and the worker both stop before the DB pool is closed
- **Consistent JSON errors** with request ids, structured logging (`slog`)
- **Swagger UI** in development

## How race conditions are prevented

Every rule below is enforced by PostgreSQL itself, not by "read, check in Go, then write". The two concurrent paths that matter most are the reservation path and the expiry path.

### 1. Overselling: atomic conditional decrement

The stock check and the decrement are a single statement, inside the same transaction as the reservation insert:

```sql
UPDATE products SET stock = stock - $2
WHERE id = $1 AND stock >= $2
RETURNING stock;
```

If no row comes back, there was not enough stock, so the transaction is rolled back and the API returns `409 insufficient_stock`. Two requests can never both see "enough stock" for the same units.

### 2. Double pickup / double cancel: conditional status transitions

A transition only succeeds if the reservation is still `pending`. Pickup also requires that it has not expired:

```sql
UPDATE reservations SET status = 'cancelled', updated_at = NOW()
WHERE id = $1 AND status = 'pending';
```

Cancelling restores the stock **in the same transaction**, and only when the status update actually affected a row. Ten concurrent cancels of one reservation therefore restore its stock exactly once. A follow-up `SELECT EXISTS` separates `404 not_found` from `409 invalid_state`.

### 3. Competing expiry workers: `FOR UPDATE SKIP LOCKED`

```sql
UPDATE reservations SET status = 'expired', updated_at = NOW()
WHERE id IN (
    SELECT id FROM reservations
    WHERE status = 'pending' AND expires_at <= NOW()
    ORDER BY expires_at
    LIMIT $1
    FOR UPDATE SKIP LOCKED
)
RETURNING product_id, quantity;
```

Each worker locks its own batch and skips rows another worker already holds, so batches never overlap. The returned rows are then restocked in the same transaction. A partial index `ON reservations (expires_at) WHERE status = 'pending'` keeps this query cheap as the table grows.

## Evidence

Each protection was verified by **removing it on purpose** and running the same concurrent integration tests against a real PostgreSQL instance.

| Scenario | Protection removed | Result without protection | Result with protection | Test |
|---|---|---|---|---|
| 50 concurrent reservations, stock 10 | plain `SELECT` then `UPDATE` instead of the atomic decrement | all 50 succeeded | exactly 10 succeed, 40 get `insufficient stock`, final stock 0 | `TestRepository_Create_NoOverselling` |
| 50 parallel `POST /reservations` over HTTP, stock 10 | — | — | 10 × `201`, 40 × `409`, final stock 0 | manual burst against the running server |
| 10 concurrent cancels of one reservation (qty 3, stock 10 → 7) | `AND status = 'pending'` | all 10 succeeded, stock became **37** | 1 succeeds, 9 get `invalid state`, stock 10 | `TestRepository_Cancel_Concurrent` |
| 20 parallel `POST /reservations/{id}/cancel` over HTTP | — | — | 1 × `200`, 19 × `409`, stock restored once | manual burst against the running server |
| 10 expiry workers draining 100 overdue reservations (qty 1) | `FOR UPDATE SKIP LOCKED` | 384–450 "expired", stock became 384–450 | exactly 100 expired, stock 100 | `TestRepository_ExpireDue_Concurrent` |

## Architecture

```mermaid
flowchart LR
    C[Client] --> R[router + middleware<br/>request id, logging, recovery]
    R --> H[handlers<br/>HTTP + error mapping]
    H --> S[services<br/>validation, TTL]
    S --> Repo[repositories<br/>SQL + transactions]
    W[expiry worker<br/>ticker + drain loop] --> Repo
    Repo --> DB[(PostgreSQL)]
```

- **handler**: decodes requests and maps domain errors to HTTP status codes. Only this layer knows about Gin.
- **service**: input validation and business rules, such as the reservation TTL. It uses an injectable clock for tests.
- **repository**: SQL and transactions with `pgx`.
- **worker**: on every tick, calls `ExpireDue` repeatedly until a batch comes back smaller than the batch size. It stops when its context is cancelled.

Interfaces are declared by the **consumer** (for example, the service defines the `Store` it needs). That keeps each layer testable with small fakes.

## API

| Method | Path | Success | Errors |
|---|---|---|---|
| `POST` | `/products` | `201` | `400` `409 duplicate_sku` |
| `GET` | `/products` | `200` | |
| `GET` | `/products/{id}` | `200` | `400` `404` |
| `POST` | `/reservations` | `201` | `400` `404` product not found, `409 insufficient_stock` |
| `POST` | `/reservations/{id}/pickup` | `200` | `400` `404` `409 invalid_state` |
| `POST` | `/reservations/{id}/cancel` | `200` | `400` `404` `409 invalid_state` |
| `GET` | `/healthz` | `200` | liveness |
| `GET` | `/readyz` | `200` | `503` when the DB is unreachable or the server is shutting down |

Any endpoint can also return `500 internal_error`. Responses use one envelope:

```json
{ "data": { "...": "..." } }
{ "error": { "code": "insufficient_stock", "message": "insufficient stock", "request_id": "..." } }
```

Interactive docs are served at **`/swagger/index.html`** when `APP_ENV=development`.

## Getting started

Requirements: Go (see `go.mod`), Docker, [goose](https://github.com/pressly/goose), and `make` (on Windows, use Git Bash).

```bash
cp .env.example .env
make db-up          # PostgreSQL 17 in Docker
make migrate-up     # create tables
make run            # API on :9090
```

Try it:

```bash
curl -X POST localhost:9090/products \
  -H 'Content-Type: application/json' \
  -d '{"sku":"TSHIRT-M","name":"T-Shirt M","price":150000,"stock":10}'

curl -X POST localhost:9090/reservations \
  -H 'Content-Type: application/json' \
  -d '{"product_id":1,"customer_name":"Budi","quantity":3}'

curl -X POST localhost:9090/reservations/1/pickup
```

### Make commands

| Command | Description |
|---|---|
| `make run` | Run the API |
| `make build` | Build the binary to `bin/api` |
| `make test` | Run all tests (integration tests need the database) |
| `make lint` | Run golangci-lint |
| `make swag` | Regenerate the Swagger docs in `docs/` |
| `make up` | Build the image and start API + PostgreSQL in Docker |
| `make migrate-up` / `migrate-down` / `migrate-status` | Manage migrations |
| `make migrate-create name=xxx` | Create a new SQL migration |

## Testing

```bash
make test
```

- **Integration tests** (`internal/product`, `internal/reservation`) run against the real PostgreSQL from `.env`. Each test truncates the tables first. They are skipped when `DB_PASSWORD` is not set.
- Packages run with `-p 1`, because both integration suites truncate the shared `products` table.
- **Unit tests** cover services, handlers (`httptest`), the router and the worker with in-memory fakes. No database is needed for these.
- **CI** (GitHub Actions) starts PostgreSQL, applies the migrations, and runs `go vet`, `golangci-lint` and `go test -race -count=1 -p 1 ./...`.

## Design decisions and trade-offs

- **The database is the source of truth for concurrency.** There are no application-level locks, so the guarantees hold across any number of API instances.
- **Restocking is transactional.** Cancelling or expiring a reservation and returning its stock commit together or not at all.
- **Expiry is done by a background worker.** Expiry is not computed on read, so the stock count is always the real available stock. The trade-off is a delay of up to one worker interval before expired stock is available again.
- **Reservation TTL (24h), worker interval (1 min) and batch size (100) are constants** in `cmd/api/main.go`, not configuration. That keeps the setup simple for now.
- **Swagger is only exposed in development.**

Possible next steps: authentication, idempotency keys for `POST /reservations`, and pagination for `GET /products`.

## Project structure

```
cmd/api/              main: configuration, wiring, graceful shutdown
internal/handler/     HTTP handlers and error mapping (Gin)
internal/product/     product model, service, repository
internal/reservation/ reservation model, service, repository
internal/worker/      reservation expiry worker
internal/router/      routes and middleware setup
core/                 framework-agnostic: config, database, logging, HTTP server
migrations/           goose SQL migrations
docs/                 generated Swagger spec (make swag)
```

## License

MIT
