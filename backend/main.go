package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trungdq2295/mini-bank/backend/internal/adapter/httpapi"
	"github.com/trungdq2295/mini-bank/backend/internal/adapter/postgres"
	"github.com/trungdq2295/mini-bank/backend/internal/usecase"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		slog.Error("DATABASE_URL is not set")
		os.Exit(1)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		slog.Error("connect to database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	store := postgres.NewStore(pool)
	if err := store.Migrate(ctx); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	slog.Info("listening", "port", port)
	if err := http.ListenAndServe(":"+port, httpapi.NewHandler(usecase.NewBank(store))); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
