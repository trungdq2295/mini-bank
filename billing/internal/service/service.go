// Package service holds the use cases. It depends on the domain and on the
// Repository and Bank interfaces, never on a concrete database or HTTP client.
package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/trungdq2295/mini-bank/billing/internal/domain"
)

type Repository interface {
	Ping(ctx context.Context) error
	SavePayment(ctx context.Context, p domain.Payment) (domain.Payment, error)
	SavePaymentWithKey(ctx context.Context, p domain.Payment, key string) (domain.Payment, error)
	FindPaymentByKey(ctx context.Context, accountID int64, key string) (domain.Payment, bool, error)
}

// Bank charges a bank account. It fails with ErrNotFound or ErrInsufficientFunds.
type Bank interface {
	Withdraw(ctx context.Context, accountID, amount int64) error
}

type Service struct {
	repo  Repository
	bank  Bank
	locks sync.Map // account and key -> *sync.Mutex, serialises payments that share a key
}

func New(repo Repository, bank Bank) *Service {
	return &Service{repo: repo, bank: bank}
}

func (s *Service) Ping(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

// Pay withdraws amount (whole VND, > 0) from the bank account, then records the payment.
// With a non-empty key, a repeated payment of the same account and key returns the first
// payment without calling the bank again. A refused payment is not remembered.
func (s *Service) Pay(ctx context.Context, accountID, amount int64, key string) (domain.Payment, error) {
	if accountID <= 0 || amount <= 0 {
		return domain.Payment{}, domain.ErrInvalid
	}
	if key == "" {
		if err := s.bank.Withdraw(ctx, accountID, amount); err != nil {
			return domain.Payment{}, err
		}
		return s.repo.SavePayment(ctx, domain.Payment{AccountID: accountID, Amount: amount})
	}
	mu, _ := s.locks.LoadOrStore(fmt.Sprintf("%d/%s", accountID, key), &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	defer mu.(*sync.Mutex).Unlock()
	if p, ok, err := s.repo.FindPaymentByKey(ctx, accountID, key); err != nil {
		return domain.Payment{}, err
	} else if ok {
		return p, nil
	}
	if err := s.bank.Withdraw(ctx, accountID, amount); err != nil {
		return domain.Payment{}, err
	}
	return s.repo.SavePaymentWithKey(ctx, domain.Payment{AccountID: accountID, Amount: amount}, key)
}
