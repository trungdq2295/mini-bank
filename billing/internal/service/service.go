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
	mu    sync.Mutex
	locks map[string]*keyLock // account and key -> lock, serialises payments that share a key
}

// keyLock is a lock that can be abandoned by a cancelled context. refs counts the
// requests that hold or wait for it; the lock leaves the map when refs drops to 0.
type keyLock struct {
	ch   chan struct{}
	refs int
}

func New(repo Repository, bank Bank) *Service {
	return &Service{repo: repo, bank: bank, locks: map[string]*keyLock{}}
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
	release, err := s.lock(ctx, fmt.Sprintf("%d/%s", accountID, key))
	if err != nil {
		return domain.Payment{}, err
	}
	defer release()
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

// lock waits for the lock of name, or for ctx to be cancelled. The returned
// function releases it and removes it from the map when nobody else uses it.
func (s *Service) lock(ctx context.Context, name string) (func(), error) {
	s.mu.Lock()
	l, ok := s.locks[name]
	if !ok {
		l = &keyLock{ch: make(chan struct{}, 1)}
		s.locks[name] = l
	}
	l.refs++
	s.mu.Unlock()
	drop := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if l.refs--; l.refs == 0 {
			delete(s.locks, name)
		}
	}
	select {
	case l.ch <- struct{}{}:
		return func() { <-l.ch; drop() }, nil
	case <-ctx.Done():
		drop()
		return nil, ctx.Err()
	}
}
