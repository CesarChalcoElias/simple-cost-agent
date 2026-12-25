package config

import (
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name     string
		portEnv  string
		wantPort string
	}{
		{name: "empty port defaults to 8080", portEnv: "", wantPort: ":8080"},
		{name: "port without colon", portEnv: "3000", wantPort: ":3000"},
		{name: "port with colon and spaces", portEnv: " :9090 ", wantPort: ":9090"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PORT", tc.portEnv)

			gotConfig, err := Load()
			if err != nil {
				t.Fatalf("Load() unexpected error %v", err)
			}

			if gotConfig.Port != tc.wantPort {
				t.Errorf("Load() expected %q; got %q", tc.wantPort, gotConfig.Port)
			}
		})
	}
}
