// Package domain holds the business types and errors. It imports only the standard library.
package domain

import "errors"

type Account struct {
	ID      int64  `json:"id"`
	Owner   string `json:"owner"`
	Balance int64  `json:"balance"`
}

var ErrNotFound = errors.New("account not found")

var ErrInsufficientFunds = errors.New("insufficient funds")
