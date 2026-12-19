// Package service holds the use cases. It depends on the domain and on the
// Repository interface, never on a concrete database.
package service

import (
	"context"

	"github.com/trungdq2295/mini-bank/backend/internal/domain"
)

type Repository interface {
	Ping(ctx context.Context) error
	CreateAccount(ctx context.Context, owner string) (domain.Account, error)
	GetAccount(ctx context.Context, id int64) (domain.Account, error)
	Deposit(ctx context.Context, id, amount int64) (domain.Account, error)
	Withdraw(ctx context.Context, id, amount int64) (domain.Account, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Ping(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

func (s *Service) CreateAccount(ctx context.Context, owner string) (domain.Account, error) {
	return s.repo.CreateAccount(ctx, owner)
}

func (s *Service) GetAccount(ctx context.Context, id int64) (domain.Account, error) {
	return s.repo.GetAccount(ctx, id)
}

// Deposit adds amount (whole VND, > 0) to the account and returns the updated account.
func (s *Service) Deposit(ctx context.Context, id, amount int64) (domain.Account, error) {
	return s.repo.Deposit(ctx, id, amount)
}

// Withdraw subtracts amount (whole VND, > 0) from the account. It fails with ErrInsufficientFunds when the balance is too low.
func (s *Service) Withdraw(ctx context.Context, id, amount int64) (domain.Account, error) {
	return s.repo.Withdraw(ctx, id, amount)
}
