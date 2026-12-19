package acceptance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cucumber/godog"
)

func TestFeatures(t *testing.T) {
	path := os.Getenv("FEATURE_FILE")
	if path == "" {
		t.Skip("FEATURE_FILE not set")
	}
	suite := godog.TestSuite{
		ScenarioInitializer: initializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{path},
			Strict:   true,
			NoColors: true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("scenarios failed")
	}
}

// Every phrase a ticket may use. Keep docs/acceptance.md in step with this list.
func initializeScenario(sc *godog.ScenarioContext) {
	w := &world{
		base:   strings.TrimRight(os.Getenv("BASE_URL"), "/"),
		dry:    os.Getenv("DRY_RUN") == "1",
		ids:    map[string]int64{},
		client: &http.Client{Timeout: 10 * time.Second},
	}
	sc.Step(`^a customer "([^"]+)" with balance ₫(-?[\d,]+)$`, w.customerWithBalance)
	sc.Step(`^(\w+) deposits ₫(-?[\d,.]+)$`, w.deposits)
	sc.Step(`^(\w+)'s balance is ₫(-?[\d,]+)$`, w.balanceIs)
	sc.Step(`^the deposit is refused$`, w.lastRefused)
}

// world is the state of one scenario. With dry set, every step only checks that it exists.
type world struct {
	base       string
	dry        bool
	ids        map[string]int64
	client     *http.Client
	lastStatus int
}

func (w *world) customerWithBalance(name, balance string) error {
	if w.dry {
		return nil
	}
	amount, err := parseVND(balance)
	if err != nil {
		return err
	}
	status, body, err := w.call(http.MethodPost, "/accounts", fmt.Sprintf(`{"owner":%q}`, name))
	if err != nil {
		return err
	}
	if status != http.StatusCreated {
		return fmt.Errorf("create account: got %d %s", status, body)
	}
	var acc struct{ ID int64 }
	if err := json.Unmarshal(body, &acc); err != nil {
		return fmt.Errorf("create account: %w", err)
	}
	w.ids[name] = acc.ID
	if amount == 0 {
		return nil
	}
	status, body, err = w.call(http.MethodPost, fmt.Sprintf("/accounts/%d/deposits", acc.ID), fmt.Sprintf(`{"amount":%d}`, amount))
	if err != nil {
		return err
	}
	if status != http.StatusCreated {
		return fmt.Errorf("give %s a starting balance of ₫%d: deposit got %d %s", name, amount, status, body)
	}
	return nil
}

// The amount is sent as written, so "₫1.5" reaches the API as 1.5.
func (w *world) deposits(name, amount string) error {
	if w.dry {
		return nil
	}
	id, err := w.id(name)
	if err != nil {
		return err
	}
	status, body, err := w.call(http.MethodPost, fmt.Sprintf("/accounts/%d/deposits", id), fmt.Sprintf(`{"amount":%s}`, strings.ReplaceAll(amount, ",", "")))
	if err != nil {
		return err
	}
	if status >= 500 {
		return fmt.Errorf("deposit: got %d %s", status, body)
	}
	w.lastStatus = status
	return nil
}

func (w *world) balanceIs(name, balance string) error {
	if w.dry {
		return nil
	}
	want, err := parseVND(balance)
	if err != nil {
		return err
	}
	id, err := w.id(name)
	if err != nil {
		return err
	}
	status, body, err := w.call(http.MethodGet, fmt.Sprintf("/accounts/%d", id), "")
	if err != nil {
		return err
	}
	var acc struct{ Balance int64 }
	if status != http.StatusOK || json.Unmarshal(body, &acc) != nil {
		return fmt.Errorf("get account: got %d %s", status, body)
	}
	if acc.Balance != want {
		return fmt.Errorf("%s's balance is ₫%d, want ₫%d", name, acc.Balance, want)
	}
	return nil
}

func (w *world) lastRefused() error {
	if w.dry {
		return nil
	}
	// 404 is not a refusal: it also means the endpoint does not exist yet.
	if w.lastStatus != http.StatusBadRequest && w.lastStatus != http.StatusUnprocessableEntity {
		return fmt.Errorf("deposit was not refused: got %d, want 400 or 422", w.lastStatus)
	}
	return nil
}

func (w *world) id(name string) (int64, error) {
	id, ok := w.ids[name]
	if !ok {
		return 0, fmt.Errorf("no customer %q in this scenario, add a Given step first", name)
	}
	return id, nil
}

func (w *world) call(method, path, body string) (int, []byte, error) {
	req, err := http.NewRequest(method, w.base+path, bytes.NewBufferString(body))
	if err != nil {
		return 0, nil, err
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := w.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	return resp.StatusCode, out, err
}

func parseVND(s string) (int64, error) {
	n, err := strconv.ParseInt(strings.ReplaceAll(s, ",", ""), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("₫%s is not a whole amount", s)
	}
	return n, nil
}
