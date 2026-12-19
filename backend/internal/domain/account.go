// Package domain holds the bank's business entities and rules. It imports nothing from the rest of the app.
package domain

import "errors"

type Account struct {
	ID      int64  `json:"id"`
	Owner   string `json:"owner"`
	Balance int64  `json:"balance"`
}

var (
	ErrNotFound      = errors.New("account not found")
	ErrOwnerRequired = errors.New("owner is required")
	ErrInvalidAmount = errors.New("amount must be greater than 0")
)

// ValidateDeposit checks a deposit amount (whole VND).
func ValidateDeposit(amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	return nil
}
