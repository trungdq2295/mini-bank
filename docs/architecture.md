# Architecture

Monorepo with a Go backend, a React frontend and Postgres.

```
browser ──► frontend (Vite, :4173) ──/api/*──► backend (Go, :8080) ──► Postgres
```

## Backend (`backend/`)

Clean architecture, all under `internal/` so nothing outside the backend can import it. Dependencies point inward: adapters → use cases → domain.

- `main.go`: reads `DATABASE_URL` and `PORT`, runs the schema migration, wires the layers, starts the HTTP server.
- `internal/domain`: `Account`, the domain errors and the deposit rule (amount above 0). Imports nothing from the app.
- `internal/usecase`: `Bank` operations (create/get account, deposit, health) and the `Repository` port they need.
- `internal/adapter/postgres`: implements `Repository` with pgx. All SQL lives here.
- `internal/adapter/httpapi`: HTTP handlers. Parses requests, calls use cases, maps domain errors to status codes, writes JSON.

Endpoints:

| Method | Path | Result |
|--------|------|--------|
| GET | `/healthz` | 200 `{"status":"ok"}`, or 503 when the database is unreachable |
| POST | `/accounts` | body `{"owner":"an"}`, 201 with the new account (balance 0) |
| GET | `/accounts/{id}` | 200 with the account, 400 for a bad id, 404 when missing |
| POST | `/accounts/{id}/deposits` | body `{"amount":50}`, 201 with the updated account. 400 when the amount is missing, not a whole number or not above 0 (or the id is bad), 404 when the account is missing |

Errors are always `{"error":"..."}`.

## Money

Amounts are whole numbers of VND in `BIGINT`. Never use floats for money.

## Frontend (`frontend/`)

- One page: Overview. Shows the account from `?account=<id>` (default 1).
- Calls the backend through `/api`, which Vite proxies to `API_URL` (default `http://localhost:8080`).
- Design: see [design.md](design.md).

## Tests

- Backend: `internal/adapter/httpapi` tests run against a real Postgres from `TEST_DATABASE_URL`, and fail if it is not set.
- Frontend: Vitest with Testing Library, `fetch` mocked.
- CI (`.github/workflows/ci.yml`) runs both on every PR.
