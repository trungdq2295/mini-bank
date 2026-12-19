# Architecture

Monorepo with a Go backend, a React frontend and Postgres.

```
browser ──► frontend (Vite, :4173) ──/api/*──► backend (Go, :8080) ──► Postgres
```

## Backend (`backend/`)

Clean architecture; dependencies point inward (`api` → `service` → `domain`, `repository` → `domain`).

- `cmd/server/main.go`: the only entry point. Reads `DATABASE_URL` and `PORT`, runs the schema migration, wires the layers, starts the HTTP server.
- `internal/domain`: `Account` and domain errors. Standard library only.
- `internal/service`: use cases, and the `Repository` interface they need.
- `internal/repository`: the Postgres implementation (pgx). All SQL lives here, and only this package imports pgx.
- `internal/api`: HTTP handlers. Validates input, calls the service, writes JSON.

New external dependency: add a package next to `repository`. New feature: domain type, service method, repository method, handler.

Endpoints:

| Method | Path | Result |
|--------|------|--------|
| GET | `/healthz` | 200 `{"status":"ok"}`, or 503 when the storage is unavailable |
| POST | `/accounts` | body `{"owner":"an"}`, 201 with the new account (balance 0) |
| GET | `/accounts/{id}` | 200 with the account, 400 for a bad id, 404 when missing |
| POST | `/accounts/{id}/deposits` | body `{"amount":50}`, 201 with the updated account. 400 when the amount is missing, not a whole number or not above 0 (or the id is bad), 404 when the account is missing |
| POST | `/accounts/{id}/withdrawals` | body `{"amount":30}`, 201 with the updated account. 400 when the amount is missing, not a whole number or not above 0 (or the id is bad), 404 when the account is missing, 422 when the amount is more than the balance |

Errors are always `{"error":"..."}`.

## Billing (`billing/`)

A separate Go module with the same layout as `backend/`, running on :8081. It keeps its data behind a storage interface defined in the service layer, with an in-memory implementation in `internal/repository` wired in by `cmd/server`; it has no database and never reads the bank's tables. It serves:

| Method | Path | Behaviour |
|---|---|---|
| GET | `/healthz` | 200 `{"status":"ok"}`, or 503 when the storage is unavailable |
| POST | `/payments` | body `{"account_id":1,"amount":30}`, pays a bill by calling `POST /accounts/{id}/withdrawals` on the bank (`BANK_URL`, default `http://localhost:8080`; `http://backend:8080` in docker-compose). 201 with the recorded payment, 400 for a bad body, 404 when the account is unknown, 422 when the funds are short. An optional `Idempotency-Key` header makes a retry safe: the same account and key answers 201 with the first payment without calling the bank again (concurrent requests charge once; a request waiting for another with the same key gives up when its context is cancelled and answers 500; locks are removed once unused; a refused payment is not remembered). Payments and keys are kept in memory |

The bank client lives in `internal/repository` behind the `Bank` interface declared by the service.

## Money

Amounts are whole numbers of VND in `BIGINT`. Never use floats for money.

## Frontend (`frontend/`)

- One page: Overview. Shows the account from `?account=<id>` (default 1).
- Calls the backend through `/api`, which Vite proxies to `API_URL` (default `http://localhost:8080`).
- Design: see [design.md](design.md).

## Tests

- Backend: `internal/api` tests run against a real Postgres from `TEST_DATABASE_URL`, and fail if it is not set.
- Frontend: Vitest with Testing Library, `fetch` mocked.
- CI (`.github/workflows/ci.yml`) runs both on every PR.
