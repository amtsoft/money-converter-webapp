// Package config_test (using package config for white-box testing) verifies
// that startup configuration loading behaves predictably under every condition:
// missing API keys, default ports, custom ports, invalid ports, and .env files.
package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestLoadFromEnv_MissingAPIKey confirms the application refuses to start
// when API_KEY is missing or contains only blank spaces (corresponds to TC-07).
func TestLoadFromEnv_MissingAPIKey(t *testing.T) {
	testCases := []struct {
		name   string
		apiKey string
	}{
		{name: "empty API_KEY", apiKey: ""},
		{name: "whitespace-only API_KEY", apiKey: "   \t  "},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// t.Setenv automatically restores the previous environment variable after the test ends.
			t.Setenv("API_KEY", tc.apiKey)
			t.Setenv("PORT", "")

			cfg, err := LoadFromEnv()
			if err == nil {
				t.Fatalf("expected an error when API_KEY is %q, but got config %+v", tc.apiKey, cfg)
			}
			if !errors.Is(err, ErrMissingAPIKey) {
				t.Errorf("expected ErrMissingAPIKey, got: %v", err)
			}
		})
	}
}

// TestLoadFromEnv_ValidWithDefaultPort confirms that providing API_KEY succeeds
// and automatically falls back to port "8080" when PORT is not set.
func TestLoadFromEnv_ValidWithDefaultPort(t *testing.T) {
	t.Setenv("API_KEY", "test-api-key-123")
	t.Setenv("PORT", "")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("unexpected error loading valid config: %v", err)
	}
	if cfg.APIKey != "test-api-key-123" {
		t.Errorf("expected APIKey %q, got %q", "test-api-key-123", cfg.APIKey)
	}
	if cfg.Port != DefaultPort {
		t.Errorf("expected default Port %q, got %q", DefaultPort, cfg.Port)
	}
}

// TestLoadFromEnv_CustomPort verifies that custom port values (with or without
// a leading colon) are parsed cleanly, while invalid ports are rejected.
func TestLoadFromEnv_CustomPort(t *testing.T) {
	testCases := []struct {
		name      string
		portEnv   string
		wantPort  string
		expectErr bool
	}{
		{name: "standard custom port", portEnv: "3000", wantPort: "3000", expectErr: false},
		{name: "port with leading colon", portEnv: ":9090", wantPort: "9090", expectErr: false},
		{name: "non-numeric port", portEnv: "abc", expectErr: true},
		{name: "port zero is invalid", portEnv: "0", expectErr: true},
		{name: "port above 65535 is invalid", portEnv: "70000", expectErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("API_KEY", "valid-key")
			t.Setenv("PORT", tc.portEnv)

			cfg, err := LoadFromEnv()
			if tc.expectErr {
				if err == nil {
					t.Fatalf("expected error for PORT=%q, got config %+v", tc.portEnv, cfg)
				}
				if !errors.Is(err, ErrInvalidPort) {
					t.Errorf("expected ErrInvalidPort, got: %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error for PORT=%q: %v", tc.portEnv, err)
			}
			if cfg.Port != tc.wantPort {
				t.Errorf("expected Port %q, got %q", tc.wantPort, cfg.Port)
			}
		})
	}
}

// TestLoad_FromDotEnvFile verifies that Load() reads settings from a ".env"
// file in the working directory when shell environment variables are unset.
func TestLoad_FromDotEnvFile(t *testing.T) {
	// Create a temporary directory with a sample .env file so we never alter real project files.
	tmpDir := t.TempDir()
	envContent := "API_KEY=dotenv-secret-key\nPORT=4040\n"
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(envContent), 0600); err != nil {
		t.Fatalf("failed to write temporary .env file: %v", err)
	}

	// Switch into the temporary directory for the duration of this test.
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir into temp dir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(origDir)
	})

	// Ensure existing shell variables do not shadow the .env values during this test.
	t.Setenv("API_KEY", "")
	t.Setenv("PORT", "")
	_ = os.Unsetenv("API_KEY")
	_ = os.Unsetenv("PORT")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected Load() to succeed using .env file, got error: %v", err)
	}
	if cfg.APIKey != "dotenv-secret-key" {
		t.Errorf("expected APIKey %q, got %q", "dotenv-secret-key", cfg.APIKey)
	}
	if cfg.Port != "4040" {
		t.Errorf("expected Port %q, got %q", "4040", cfg.Port)
	}
}
