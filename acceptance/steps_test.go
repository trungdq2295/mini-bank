package acceptance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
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
		base:    strings.TrimRight(os.Getenv("BASE_URL"), "/"),
		billing: strings.TrimRight(os.Getenv("BILLING_URL"), "/"),
		dry:     os.Getenv("DRY_RUN") == "1",
		ids:     map[string]int64{},
		client:  &http.Client{Timeout: 10 * time.Second},
	}
	sc.Step(`^a customer "([^"]+)" with balance ₫(-?[\d,]+)$`, w.customerWithBalance)
	sc.Step(`^(\w+) deposits ₫(-?[\d,.]+)$`, w.deposits)
	sc.Step(`^(\w+) withdraws ₫(-?[\d,.]+)$`, w.withdraws)
	sc.Step(`^(\w+)'s balance is ₫(-?[\d,]+)$`, w.balanceIs)
	sc.Step(`^(\w+) pays a bill of ₫(-?[\d,.]+)(?: with key "([^"]+)")?$`, w.paysBill)
	sc.Step(`^the (deposit|withdrawal|payment) is refused$`, w.lastRefused)
	sc.Step(`^the billing service is healthy$`, w.billingHealthy)
	sc.Step(`^every main package in "([^"]+)" is under "([^"]+)"$`, w.mainsUnder)
	sc.Step(`^only packages under "([^"]+)" import "([^"]+)"$`, w.onlyUnderImport)
	sc.Step(`^package "([^"]+)" imports only the standard library$`, w.importsOnlyStd)
}

// world is the state of one scenario. With dry set, every step only checks that it exists.
type world struct {
	base       string
	billing    string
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

func (w *world) deposits(name, amount string) error {
	return w.move(name, amount, "deposits")
}

func (w *world) withdraws(name, amount string) error {
	return w.move(name, amount, "withdrawals")
}

// The amount is sent as written, so "₫1.5" reaches the API as 1.5.
func (w *world) move(name, amount, kind string) error {
	if w.dry {
		return nil
	}
	id, err := w.id(name)
	if err != nil {
		return err
	}
	status, body, err := w.call(http.MethodPost, fmt.Sprintf("/accounts/%d/%s", id, kind), fmt.Sprintf(`{"amount":%s}`, strings.ReplaceAll(amount, ",", "")))
	if err != nil {
		return err
	}
	if status >= 500 {
		return fmt.Errorf("POST %s: got %d %s", kind, status, body)
	}
	w.lastStatus = status
	return nil
}

// The amount is sent as written, like move. A key is sent as the Idempotency-Key header.
func (w *world) paysBill(name, amount, key string) error {
	if w.dry {
		return nil
	}
	id, err := w.id(name)
	if err != nil {
		return err
	}
	header := http.Header{}
	if key != "" {
		header.Set("Idempotency-Key", key)
	}
	status, body, err := w.callURL(http.MethodPost, w.billing+"/payments", fmt.Sprintf(`{"account_id":%d,"amount":%s}`, id, strings.ReplaceAll(amount, ",", "")), header)
	if err != nil {
		return err
	}
	if status >= 500 {
		return fmt.Errorf("POST billing /payments: got %d %s", status, body)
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

func (w *world) lastRefused(kind string) error {
	if w.dry {
		return nil
	}
	// 404 is not a refusal: it also means the endpoint does not exist yet.
	if w.lastStatus != http.StatusBadRequest && w.lastStatus != http.StatusUnprocessableEntity {
		return fmt.Errorf("%s was not refused: got %d, want 400 or 422", kind, w.lastStatus)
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
	return w.callURL(method, w.base+path, body, nil)
}

func (w *world) callURL(method, url, body string, header http.Header) (int, []byte, error) {
	req, err := http.NewRequest(method, url, bytes.NewBufferString(body))
	if err != nil {
		return 0, nil, err
	}
	for k, v := range header {
		req.Header[k] = v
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

type goPackage struct {
	dir     string // relative to the repo root, slash separated
	name    string
	imports []string
}

// packages lists the non-test Go packages of the module that contains dir (relative to the repo root).
func packages(dir string) ([]goPackage, error) {
	root, err := filepath.Abs("..")
	if err != nil {
		return nil, err
	}
	mod := filepath.Join(root, filepath.FromSlash(dir))
	for {
		if _, err := os.Stat(filepath.Join(mod, "go.mod")); err == nil {
			break
		}
		if mod == root || mod == filepath.Dir(mod) {
			return nil, fmt.Errorf("no go.mod in %q or above it", dir)
		}
		mod = filepath.Dir(mod)
	}
	cmd := exec.Command("go", "list", "-e", "-f", "{{.Dir}}|{{.Name}}|{{join .Imports \",\"}}", "./...")
	cmd.Dir = mod
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list in %s: %w", mod, err)
	}
	var pkgs []goPackage
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		parts := strings.SplitN(line, "|", 3)
		if len(parts) != 3 {
			continue
		}
		rel, err := filepath.Rel(root, parts[0])
		if err != nil {
			return nil, err
		}
		p := goPackage{dir: filepath.ToSlash(rel), name: parts[1]}
		if parts[2] != "" {
			p.imports = strings.Split(parts[2], ",")
		}
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}

func under(dir, parent string) bool {
	return dir == parent || strings.HasPrefix(dir, parent+"/")
}

func (w *world) mainsUnder(dir, parent string) error {
	if w.dry {
		return nil
	}
	pkgs, err := packages(dir)
	if err != nil {
		return err
	}
	var found int
	var outside []string
	for _, p := range pkgs {
		if p.name != "main" || !under(p.dir, dir) {
			continue
		}
		found++
		if !under(p.dir, parent) {
			outside = append(outside, p.dir)
		}
	}
	if found == 0 {
		return fmt.Errorf("no main package in %s", dir)
	}
	if len(outside) > 0 {
		return fmt.Errorf("main packages outside %s: %s", parent, strings.Join(outside, ", "))
	}
	return nil
}

// The import path matches itself and its subpackages, so "github.com/jackc/pgx/v5" covers pgxpool too.
func (w *world) onlyUnderImport(parent, path string) error {
	if w.dry {
		return nil
	}
	pkgs, err := packages(parent)
	if err != nil {
		return err
	}
	var exists bool
	var outside []string
	for _, p := range pkgs {
		if under(p.dir, parent) {
			exists = true
			continue
		}
		for _, imp := range p.imports {
			if under(imp, path) {
				outside = append(outside, p.dir+" imports "+imp)
			}
		}
	}
	if !exists {
		return fmt.Errorf("no Go package under %s", parent)
	}
	if len(outside) > 0 {
		return fmt.Errorf("outside %s: %s", parent, strings.Join(outside, "; "))
	}
	return nil
}

// Covers the package and every package below it. Standard library paths have no dot in their first element.
func (w *world) importsOnlyStd(dir string) error {
	if w.dry {
		return nil
	}
	pkgs, err := packages(dir)
	if err != nil {
		return err
	}
	var exists bool
	var bad []string
	for _, p := range pkgs {
		if !under(p.dir, dir) {
			continue
		}
		exists = true
		for _, imp := range p.imports {
			if first, _, _ := strings.Cut(imp, "/"); strings.Contains(first, ".") {
				bad = append(bad, p.dir+" imports "+imp)
			}
		}
	}
	if !exists {
		return fmt.Errorf("no Go package under %s", dir)
	}
	if len(bad) > 0 {
		return fmt.Errorf("not standard library: %s", strings.Join(bad, "; "))
	}
	return nil
}

// Retries for 30 s: compose reports the container started before the server listens.
func (w *world) billingHealthy() error {
	if w.dry {
		return nil
	}
	if w.billing == "" {
		return fmt.Errorf("BILLING_URL is not set")
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		status, body, err := w.callURL(http.MethodGet, w.billing+"/healthz", "", nil)
		if err == nil && status == http.StatusOK {
			return nil
		}
		if time.Now().After(deadline) {
			if err != nil {
				return fmt.Errorf("billing /healthz: %w", err)
			}
			return fmt.Errorf("billing /healthz: got %d %s", status, body)
		}
		time.Sleep(time.Second)
	}
}
