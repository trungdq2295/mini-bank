# Runbook

## Run locally

```
docker compose up -d --build
```

- Frontend: http://localhost:4173
- Backend: http://localhost:8080/healthz
- Billing: http://localhost:8081/healthz

Create an account to see it on the Overview page:

```
curl -X POST localhost:8080/accounts -d '{"owner":"an"}'
```

## Run tests

```
docker run -d --name minibank-pg -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=minibank_test -p 55432:5432 postgres:18.7
cd backend && TEST_DATABASE_URL=postgres://postgres:postgres@localhost:55432/minibank_test go test -race ./...
cd frontend && npm ci && npm test
```

## Alerts

### Backend unhealthy

`/healthz` returns 503 or does not answer.

1. Check the backend logs: `docker compose logs backend`. Look for `healthz: database ping failed`.
2. Check Postgres is up: `docker compose ps postgres`.
3. If Postgres is down, start it again: `docker compose up -d postgres`.

Fixed when `/healthz` returns 200.
