// Package service holds the use cases. It depends on the domain and on the
// Repository and Bank interfaces, never on a concrete database or HTTP client.
package service

import (
	"context"

	"github.com/trungdq2295/mini-bank/billing/internal/domain"
)

type Repository interface {
	Ping(ctx context.Context) error
	SavePayment(ctx context.Context, p domain.Payment) (domain.Payment, error)
}

// Bank charges a bank account. It fails with ErrNotFound or ErrInsufficientFunds.
type Bank interface {
	Withdraw(ctx context.Context, accountID, amount int64) error
}

type Service struct {
	repo Repository
	bank Bank
}

func New(repo Repository, bank Bank) *Service {
	return &Service{repo: repo, bank: bank}
}

func (s *Service) Ping(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

// Pay withdraws amount (whole VND, > 0) from the bank account, then records the payment.
func (s *Service) Pay(ctx context.Context, accountID, amount int64) (domain.Payment, error) {
	if accountID <= 0 || amount <= 0 {
		return domain.Payment{}, domain.ErrInvalid
	}
	if err := s.bank.Withdraw(ctx, accountID, amount); err != nil {
		return domain.Payment{}, err
	}
	return s.repo.SavePayment(ctx, domain.Payment{AccountID: accountID, Amount: amount})
}
