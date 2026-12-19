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
	"github.com/trungdq2295/mini-bank/backend/internal/repository"
	"github.com/trungdq2295/mini-bank/backend/internal/service"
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
	store := repository.New(pool)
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
	srv := httptest.NewServer(NewHandler(service.New(repository.New(pool))))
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
	srv := httptest.NewServer(NewHandler(service.New(repository.New(pool))))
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
	do(t, srv, "POST", "/accounts", `{"owner":"an"}`)
	code, out := do(t, srv, "POST", "/accounts/1/deposits", `{"amount":50}`)
	if code != http.StatusCreated || out["balance"] != float64(50) {
		t.Fatalf("got %d %v", code, out)
	}
	for _, body := range []string{`{"amount":0}`, `{"amount":-5}`, `{"amount":1.5}`, `{}`, `{"amount":"x"}`} {
		if code, _ := do(t, srv, "POST", "/accounts/1/deposits", body); code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", body, code)
		}
	}
	if code, _ := do(t, srv, "POST", "/accounts/99/deposits", `{"amount":5}`); code != http.StatusNotFound {
		t.Errorf("missing account: got %d", code)
	}
	_, out = do(t, srv, "GET", "/accounts/1", "")
	if out["balance"] != float64(50) {
		t.Fatalf("balance %v", out["balance"])
	}
}

func TestWithdraw(t *testing.T) {
	srv := newTestServer(t)
	do(t, srv, "POST", "/accounts", `{"owner":"an"}`)
	do(t, srv, "POST", "/accounts/1/deposits", `{"amount":100}`)
	code, out := do(t, srv, "POST", "/accounts/1/withdrawals", `{"amount":30}`)
	if code != http.StatusCreated || out["balance"] != float64(70) {
		t.Fatalf("got %d %v", code, out)
	}
	for _, body := range []string{`{"amount":0}`, `{"amount":-5}`, `{"amount":1.5}`, `{}`} {
		if code, _ := do(t, srv, "POST", "/accounts/1/withdrawals", body); code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", body, code)
		}
	}
	if code, _ := do(t, srv, "POST", "/accounts/1/withdrawals", `{"amount":71}`); code != http.StatusUnprocessableEntity {
		t.Errorf("too large: got %d, want 422", code)
	}
	if code, _ := do(t, srv, "POST", "/accounts/99/withdrawals", `{"amount":5}`); code != http.StatusNotFound {
		t.Errorf("missing account: got %d", code)
	}
	_, out = do(t, srv, "GET", "/accounts/1", "")
	if out["balance"] != float64(70) {
		t.Fatalf("balance %v", out["balance"])
	}
}
