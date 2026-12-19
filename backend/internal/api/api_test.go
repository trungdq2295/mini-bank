package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trungdq2295/mini-bank/backend/internal/bank"
)

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	store := bank.NewStore(pool)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := pool.Exec(context.Background(), "TRUNCATE accounts RESTART IDENTITY"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return pool
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	pool := newTestPool(t)
	srv := httptest.NewServer(NewHandler(bank.NewStore(pool)))
	t.Cleanup(func() {
		srv.Close()
		pool.Close()
	})
	return srv
}

func do(t *testing.T, srv *httptest.Server, method, path, body string) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestHealthzOK(t *testing.T) {
	srv := newTestServer(t)

	status, body := do(t, srv, http.MethodGet, "/healthz", "")

	if status != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("got %d %v, want 200 status ok", status, body)
	}
}

func TestHealthzDatabaseDown(t *testing.T) {
	pool := newTestPool(t)
	srv := httptest.NewServer(NewHandler(bank.NewStore(pool)))
	defer srv.Close()
	pool.Close()

	status, body := do(t, srv, http.MethodGet, "/healthz", "")

	if status != http.StatusServiceUnavailable || body["status"] != "unavailable" {
		t.Fatalf("got %d %v, want 503 status unavailable", status, body)
	}
}

func TestCreateAccount(t *testing.T) {
	srv := newTestServer(t)

	status, body := do(t, srv, http.MethodPost, "/accounts", `{"owner":"an"}`)

	if status != http.StatusCreated {
		t.Fatalf("got %d %v, want 201", status, body)
	}
	if body["id"] != float64(1) || body["owner"] != "an" || body["balance"] != float64(0) {
		t.Fatalf("got %v, want id 1, owner an, balance 0", body)
	}
}

func TestCreateAccountInvalidJSON(t *testing.T) {
	srv := newTestServer(t)

	status, body := do(t, srv, http.MethodPost, "/accounts", `{"owner":`)

	if status != http.StatusBadRequest || body["error"] == nil {
		t.Fatalf("got %d %v, want 400 with error", status, body)
	}
}

func TestCreateAccountEmptyOwner(t *testing.T) {
	srv := newTestServer(t)

	status, body := do(t, srv, http.MethodPost, "/accounts", `{"owner":"  "}`)

	if status != http.StatusBadRequest || body["error"] == nil {
		t.Fatalf("got %d %v, want 400 with error", status, body)
	}
}

func TestGetAccount(t *testing.T) {
	srv := newTestServer(t)
	do(t, srv, http.MethodPost, "/accounts", `{"owner":"an"}`)

	status, body := do(t, srv, http.MethodGet, "/accounts/1", "")

	if status != http.StatusOK || body["id"] != float64(1) || body["owner"] != "an" || body["balance"] != float64(0) {
		t.Fatalf("got %d %v, want 200 id 1, owner an, balance 0", status, body)
	}
}

func TestGetAccountInvalidID(t *testing.T) {
	srv := newTestServer(t)

	status, body := do(t, srv, http.MethodGet, "/accounts/abc", "")

	if status != http.StatusBadRequest || body["error"] == nil {
		t.Fatalf("got %d %v, want 400 with error", status, body)
	}
}

func TestGetAccountNotFound(t *testing.T) {
	srv := newTestServer(t)

	status, body := do(t, srv, http.MethodGet, "/accounts/42", "")

	if status != http.StatusNotFound || body["error"] == nil {
		t.Fatalf("got %d %v, want 404 with error", status, body)
	}
}

func TestDeposit(t *testing.T) {
	srv := newTestServer(t)
	do(t, srv, http.MethodPost, "/accounts", `{"owner":"an"}`)

	for _, want := range []float64{100, 150} {
		amount := "100"
		if want == 150 {
			amount = "50"
		}
		status, body := do(t, srv, http.MethodPost, "/accounts/1/deposits", `{"amount":`+amount+`}`)
		if status != http.StatusCreated || body["balance"] != want {
			t.Fatalf("got %d %v, want 201 balance %v", status, body, want)
		}
	}
	_, body := do(t, srv, http.MethodGet, "/accounts/1", "")
	if body["balance"] != float64(150) {
		t.Fatalf("balance = %v, want 150", body["balance"])
	}
}

func TestDepositInvalid(t *testing.T) {
	srv := newTestServer(t)
	do(t, srv, http.MethodPost, "/accounts", `{"owner":"an"}`)

	for _, body := range []string{`{"amount":0}`, `{"amount":-5}`, `{"amount":1.5}`, `{}`, `nope`} {
		if status, _ := do(t, srv, http.MethodPost, "/accounts/1/deposits", body); status != http.StatusBadRequest {
			t.Fatalf("%s: got %d, want 400", body, status)
		}
	}
}

func TestDepositNotFound(t *testing.T) {
	srv := newTestServer(t)
	if status, _ := do(t, srv, http.MethodPost, "/accounts/99/deposits", `{"amount":100}`); status != http.StatusNotFound {
		t.Fatalf("got %d, want 404", status)
	}
}
