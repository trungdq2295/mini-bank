package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/trungdq2295/mini-bank/backend/internal/api"
	"github.com/trungdq2295/mini-bank/backend/internal/repository"
	"github.com/trungdq2295/mini-bank/backend/internal/service"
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
	store, err := repository.Open(ctx, dbURL)
	if err != nil {
		slog.Error("connect to database", "err", err)
		os.Exit(1)
	}
	defer store.Close()

	if err := store.Migrate(ctx); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	slog.Info("listening", "port", port)
	if err := http.ListenAndServe(":"+port, api.NewHandler(service.New(store))); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
