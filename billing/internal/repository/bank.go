package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/trungdq2295/mini-bank/billing/internal/domain"
)

// Bank calls the bank's HTTP API.
type Bank struct {
	url    string
	client *http.Client
}

func NewBank(url string) *Bank {
	return &Bank{url: strings.TrimRight(url, "/"), client: &http.Client{Timeout: 10 * time.Second}}
}

// Withdraw takes amount from the bank account. It maps the bank's 404 and 422 to domain errors.
func (b *Bank) Withdraw(ctx context.Context, accountID, amount int64) error {
	body, _ := json.Marshal(map[string]int64{"amount": amount})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/accounts/%d/withdrawals", b.url, accountID), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusCreated:
		return nil
	case http.StatusNotFound:
		return domain.ErrNotFound
	case http.StatusUnprocessableEntity:
		return domain.ErrInsufficientFunds
	case http.StatusBadRequest:
		return domain.ErrInvalid
	}
	return fmt.Errorf("bank withdraw: unexpected status %d", resp.StatusCode)
}
