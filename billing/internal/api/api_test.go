package api_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/trungdq2295/mini-bank/billing/internal/api"
	"github.com/trungdq2295/mini-bank/billing/internal/domain"
	"github.com/trungdq2295/mini-bank/billing/internal/service"
)

type fakeRepo struct{ err error }

func (f fakeRepo) Ping(context.Context) error { return f.err }

func (f fakeRepo) SavePayment(_ context.Context, p domain.Payment) (domain.Payment, error) {
	p.ID = 1
	return p, nil
}

func (f fakeRepo) SavePaymentWithKey(_ context.Context, p domain.Payment, _ string) (domain.Payment, error) {
	p.ID = 1
	return p, nil
}

func (f fakeRepo) FindPaymentByKey(context.Context, int64, string) (domain.Payment, bool, error) {
	return domain.Payment{}, false, nil
}

type fakeBank struct{ err error }

func (f fakeBank) Withdraw(context.Context, int64, int64) error { return f.err }

func TestPay(t *testing.T) {
	tests := []struct {
		name string
		body string
		err  error
		code int
	}{
		{"paid", `{"account_id":1,"amount":30}`, nil, http.StatusCreated},
		{"short funds", `{"account_id":1,"amount":30}`, domain.ErrInsufficientFunds, http.StatusUnprocessableEntity},
		{"unknown account", `{"account_id":9,"amount":30}`, domain.ErrNotFound, http.StatusNotFound},
		{"bad amount", `{"account_id":1,"amount":0}`, nil, http.StatusBadRequest},
		{"bad json", `x`, nil, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := api.NewHandler(service.New(fakeRepo{}, fakeBank{tt.err}))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/payments", strings.NewReader(tt.body)))
			if rec.Code != tt.code {
				t.Fatalf("got %d %s", rec.Code, rec.Body)
			}
		})
	}
}

func TestHealthz(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code int
		body string
	}{
		{"ok", nil, http.StatusOK, `"ok"`},
		{"unavailable", errors.New("down"), http.StatusServiceUnavailable, `"unavailable"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := api.NewHandler(service.New(fakeRepo{tt.err}, fakeBank{}))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
			if rec.Code != tt.code || !strings.Contains(rec.Body.String(), tt.body) {
				t.Fatalf("got %d %s", rec.Code, rec.Body)
			}
		})
	}
}
