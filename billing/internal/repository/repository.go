// Package repository is the in-memory implementation of the service Repository.
// It can be replaced by a database-backed one without touching the service.
package repository

import "context"

type Repository struct{}

func New() *Repository {
	return &Repository{}
}

func (s *Repository) Ping(ctx context.Context) error {
	return ctx.Err()
}
