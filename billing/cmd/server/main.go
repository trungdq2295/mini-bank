package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/trungdq2295/mini-bank/billing/internal/api"
	"github.com/trungdq2295/mini-bank/billing/internal/repository"
	"github.com/trungdq2295/mini-bank/billing/internal/service"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	slog.Info("listening", "port", port)
	if err := http.ListenAndServe(":"+port, api.NewHandler(service.New(repository.New()))); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
