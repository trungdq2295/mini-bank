// Package service holds the use cases. It depends on the domain and on the
// Repository interface, never on a concrete database.
package service

import "context"

type Repository interface {
	Ping(ctx context.Context) error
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
