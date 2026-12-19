package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/trungdq2295/mini-bank/billing/internal/domain"
	"github.com/trungdq2295/mini-bank/billing/internal/service"
)

type handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) http.Handler {
	h := &handler{svc: svc}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.healthz)
	mux.HandleFunc("POST /payments", h.pay)
	return mux
}

func (h *handler) healthz(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Ping(r.Context()); err != nil {
		slog.Error("healthz: storage ping failed", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handler) pay(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AccountID json.Number `json:"account_id"`
		Amount    json.Number `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	accountID, err1 := strconv.ParseInt(req.AccountID.String(), 10, 64)
	amount, err2 := strconv.ParseInt(req.Amount.String(), 10, 64)
	if err1 != nil || err2 != nil || accountID <= 0 || amount <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "account_id and amount must be whole numbers above 0"})
		return
	}
	payment, err := h.svc.Pay(r.Context(), accountID, amount, r.Header.Get("Idempotency-Key"))
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "account not found"})
	case errors.Is(err, domain.ErrInsufficientFunds):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "insufficient funds"})
	case errors.Is(err, domain.ErrInvalid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payment"})
	case err != nil:
		slog.Error("pay failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	default:
		writeJSON(w, http.StatusCreated, payment)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
