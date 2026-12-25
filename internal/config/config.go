package config

import (
	"os"
	"strings"
)

type Config struct {
	Port           string
	DeepSeekAPIKey string
}

func Load() (Config, error) {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = ":8080"
	} else if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}

	deepSeekAPIKey := strings.TrimSpace(os.Getenv("DEEPSEEK_API_KEY"))

	return Config{
		Port:           port,
		DeepSeekAPIKey: deepSeekAPIKey,
	}, nil
}
