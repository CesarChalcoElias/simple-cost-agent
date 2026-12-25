package config

import (
	"testing"
)

func TestConfig_EmptyPort(t *testing.T) {
	t.Setenv("PORT", "")

	gotConfig, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	wantPort := ":8080"
	if gotConfig.Port != wantPort {
		t.Errorf("Load().Port = %q; want %q", gotConfig.Port, wantPort)
	}
}
