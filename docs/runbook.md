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

### Deploy alert

The deploy workflow (.github/workflows/deploy.yml) runs on every push to main. It deploys postgres, backend and billing from deploy/k8s/ into a kind cluster inside the run, then runs acceptance/smoke.feature against it. The cluster is deleted when the run ends. When any step fails, the workflow opens an issue labelled **alert** with the failing scenarios, the pods and the last log lines of backend and billing.

1. Open the run linked in the issue and find the first failed step.
2. If the smoke test failed, read the failing scenario and the logs in the issue. For example, `pay failed` with `no such host` in the billing logs means billing cannot reach the bank: check BANK_URL in deploy/k8s/billing.yaml.
3. If the issue says "Planted fault: billing-no-bank", the failure was on purpose, to test this path. Close the issue.
4. To fix a real failure with the factory, open a new issue with acceptance criteria and label it **factory**. An alert issue cannot go to the factory as it is: it says what broke, not what correct looks like.

To run the deploy again, or with a planted fault: Actions, deploy, Run workflow, then pick the fault.

Fixed when the deploy run on main passes.
