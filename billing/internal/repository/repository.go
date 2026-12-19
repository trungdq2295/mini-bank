// Package repository holds the in-memory payment store and the HTTP client of the bank.
// The store can be replaced by a database-backed one without touching the service.
package repository

import (
	"context"
	"sync"

	"github.com/trungdq2295/mini-bank/billing/internal/domain"
)

type Repository struct {
	mu       sync.Mutex
	payments []domain.Payment
	keys     map[keyed]domain.Payment
}

type keyed struct {
	accountID int64
	key       string
}

func New() *Repository {
	return &Repository{keys: map[keyed]domain.Payment{}}
}

func (s *Repository) Ping(ctx context.Context) error {
	return ctx.Err()
}

// SavePayment records the payment and returns it with its id.
func (s *Repository) SavePayment(_ context.Context, p domain.Payment) (domain.Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = int64(len(s.payments) + 1)
	s.payments = append(s.payments, p)
	return p, nil
}

// SavePaymentWithKey records the payment and remembers it under the account and idempotency key.
func (s *Repository) SavePaymentWithKey(ctx context.Context, p domain.Payment, key string) (domain.Payment, error) {
	p, err := s.SavePayment(ctx, p)
	if err != nil {
		return p, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys[keyed{p.AccountID, key}] = p
	return p, nil
}

// FindPaymentByKey returns the payment remembered for the account and key.
func (s *Repository) FindPaymentByKey(_ context.Context, accountID int64, key string) (domain.Payment, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.keys[keyed{accountID, key}]
	return p, ok, nil
}
