# Acceptance scenarios

Tickets describe what must be true in Given/When/Then scenarios under **## Acceptance criteria**. Each line must use one of the phrases below. A line that matches no phrase stops the factory before any code is written.

```
Scenario: deposit adds to the balance
  Given a customer "An" with balance ₫100
  When An deposits ₫50
  Then An's balance is ₫150
```

## Phrases

| Phrase | What it does |
|--------|--------------|
| Given a customer "NAME" with balance ₫N | Opens an account for NAME and deposits N (nothing when N is 0) |
| When NAME deposits ₫N | Deposits N into NAME's account. A refusal is fine here, the next lines decide |
| Then NAME's balance is ₫N | NAME's balance is exactly N |
| When NAME withdraws ₫N | Withdraws N from NAME's account (POST /accounts/ID/withdrawals with {"amount": N}). A refusal is fine here, the next lines decide |
| When NAME pays a bill of ₫N / When NAME pays a bill of ₫N with key "KEY" | Pays N from NAME's account through billing (POST /payments on BILLING_URL with {"account_id": NAME's bank account id, "amount": N}, and KEY as the Idempotency-Key header when given). A refusal is fine here, the next lines decide |
| Then the deposit is refused / Then the withdrawal is refused / Then the payment is refused | The last deposit, withdrawal or payment was rejected as invalid (400 or 422). A missing endpoint (404) does not count |
| Then the billing service is healthy | GET /healthz on billing (BILLING_URL, default http://localhost:8081) returns 200 within 30 s |
| Then every main package in "DIR" is under "CMD" | Every entry point (package main) in DIR sits under CMD, and there is at least one |
| Then only packages under "DIR" import "PATH" | No package outside DIR imports PATH or anything below it. DIR must contain a package |
| Then package "DIR" imports only the standard library | DIR and the packages below it import nothing outside the Go standard library. DIR must exist |

The last three read the code with `go list` and do not need the app. DIR is relative to the repo root, for example `backend/internal/domain`. Imports in test files are not checked.

Amounts are whole VND. Commas are allowed: ₫1,000,000. **And** and **But** can replace Given, When or Then.

## Adding a phrase

Phrases are code in [acceptance/steps_test.go](../acceptance/steps_test.go), written and reviewed by an engineer, never by the factory's coding agent. Add the step there and a row here in the same PR.

## Running scenarios

```
BASE_URL=http://localhost:8080 acceptance/run.sh path/to/file.feature
DRY_RUN=1 acceptance/run.sh path/to/file.feature   # only checks every line has a phrase
```
