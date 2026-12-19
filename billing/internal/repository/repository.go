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
}

func New() *Repository {
	return &Repository{}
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
