package main

import (
	"log/slog"
	"net/http"
	"os"

	"simple-cost-agent/internal/config"
	"simple-cost-agent/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	router := server.NewRouter()
	if err := http.ListenAndServe(cfg.Port, router); err != nil {
		slog.Error("Server failed...", "error", err)
		os.Exit(1)
	}
}
