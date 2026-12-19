// Package domain holds the billing entities and errors. Standard library only.
package domain

import "errors"

var (
	ErrNotFound          = errors.New("account not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalid           = errors.New("invalid payment")
)

// Payment is a bill paid from a bank account.
type Payment struct {
	ID        int64 `json:"id"`
	AccountID int64 `json:"account_id"`
	Amount    int64 `json:"amount"`
}
