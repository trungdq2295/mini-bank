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
| Then the deposit is refused | The last deposit was rejected as invalid (400 or 422). A missing endpoint (404) does not count |

Amounts are whole VND. Commas are allowed: ₫1,000,000. **And** and **But** can replace Given, When or Then.

## Adding a phrase

Phrases are code in [acceptance/steps_test.go](../acceptance/steps_test.go), written and reviewed by an engineer, never by the factory's coding agent. Add the step there and a row here in the same PR.

## Running scenarios

```
BASE_URL=http://localhost:8080 acceptance/run.sh path/to/file.feature
DRY_RUN=1 acceptance/run.sh path/to/file.feature   # only checks every line has a phrase
```
