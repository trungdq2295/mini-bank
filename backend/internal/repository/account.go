// Package repository is the Postgres implementation of the service Repository. All SQL lives here.
package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trungdq2295/mini-bank/backend/internal/domain"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Open connects to Postgres at url.
func Open(ctx context.Context, url string) (*Repository, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	return New(pool), nil
}

func (s *Repository) Close() {
	s.pool.Close()
}

const schema = `
CREATE TABLE IF NOT EXISTS accounts (
	id         BIGSERIAL PRIMARY KEY,
	owner      TEXT NOT NULL,
	balance    BIGINT NOT NULL DEFAULT 0,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`

func (s *Repository) Migrate(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, schema)
	return err
}

func (s *Repository) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Repository) CreateAccount(ctx context.Context, owner string) (domain.Account, error) {
	a := domain.Account{Owner: owner}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO accounts (owner) VALUES ($1) RETURNING id, balance`, owner,
	).Scan(&a.ID, &a.Balance)
	return a, err
}

func (s *Repository) GetAccount(ctx context.Context, id int64) (domain.Account, error) {
	var a domain.Account
	err := s.pool.QueryRow(ctx,
		`SELECT id, owner, balance FROM accounts WHERE id = $1`, id,
	).Scan(&a.ID, &a.Owner, &a.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, domain.ErrNotFound
	}
	return a, err
}

// Deposit adds amount (whole VND, > 0) to the account and returns the updated account.
func (s *Repository) Deposit(ctx context.Context, id, amount int64) (domain.Account, error) {
	var a domain.Account
	err := s.pool.QueryRow(ctx,
		`UPDATE accounts SET balance = balance + $2 WHERE id = $1 RETURNING id, owner, balance`, id, amount,
	).Scan(&a.ID, &a.Owner, &a.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, domain.ErrNotFound
	}
	return a, err
}

// Withdraw subtracts amount (whole VND, > 0) from the account in one statement, so the balance never goes below 0.
func (s *Repository) Withdraw(ctx context.Context, id, amount int64) (domain.Account, error) {
	var a domain.Account
	err := s.pool.QueryRow(ctx,
		`UPDATE accounts SET balance = balance - $2 WHERE id = $1 AND balance >= $2 RETURNING id, owner, balance`, id, amount,
	).Scan(&a.ID, &a.Owner, &a.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, gerr := s.GetAccount(ctx, id); gerr != nil {
			return domain.Account{}, gerr
		}
		return domain.Account{}, domain.ErrInsufficientFunds
	}
	return a, err
}
