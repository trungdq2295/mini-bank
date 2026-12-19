// Package usecase holds the application's operations. It depends on the domain and on the
// Repository port, never on HTTP or Postgres.
package usecase

import (
	"context"
	"strings"

	"github.com/trungdq2295/mini-bank/backend/internal/domain"
)

// Repository is the storage port implemented by adapters.
type Repository interface {
	Ping(ctx context.Context) error
	CreateAccount(ctx context.Context, owner string) (domain.Account, error)
	GetAccount(ctx context.Context, id int64) (domain.Account, error)
	Deposit(ctx context.Context, id, amount int64) (domain.Account, error)
}

type Bank struct {
	repo Repository
}

func NewBank(repo Repository) *Bank {
	return &Bank{repo: repo}
}

func (b *Bank) Health(ctx context.Context) error {
	return b.repo.Ping(ctx)
}

func (b *Bank) CreateAccount(ctx context.Context, owner string) (domain.Account, error) {
	owner = strings.TrimSpace(owner)
	if owner == "" {
		return domain.Account{}, domain.ErrOwnerRequired
	}
	return b.repo.CreateAccount(ctx, owner)
}

func (b *Bank) GetAccount(ctx context.Context, id int64) (domain.Account, error) {
	return b.repo.GetAccount(ctx, id)
}

func (b *Bank) Deposit(ctx context.Context, id, amount int64) (domain.Account, error) {
	if err := domain.ValidateDeposit(amount); err != nil {
		return domain.Account{}, err
	}
	return b.repo.Deposit(ctx, id, amount)
}
