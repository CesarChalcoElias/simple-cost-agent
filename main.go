package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/CesarChalcoElias/simple-cost-agent/server"
)

func main() {
	router := server.NewRouter()
	if err := http.ListenAndServe(":8080", router); err != nil {
		slog.Error("Server failed...", "error", err)
		os.Exit(1)
	}
}
