// Package config has one clear job: loading the application's startup settings
// (the exchange-rate API key and the server's listening port) and verifying
// that they are valid before the web server starts.
//
// Why separate this from main.go?
// Putting configuration in its own package follows the "Separation of Concerns"
// principle: main.go stays short and readable, and we can write automated tests
// for configuration validation without starting the entire web server.
package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// DefaultPort is the local network port the web server uses when the user does
// not specify a custom PORT environment variable.
const DefaultPort = "8080"

// Predefined error values make it easy for both humans and automated tests to
// identify the exact reason startup configuration failed.
var (
	// ErrMissingAPIKey is returned when API_KEY is not set anywhere in the environment.
	ErrMissingAPIKey = errors.New("API_KEY environment variable is required")

	// ErrInvalidPort is returned when PORT is set to something other than a valid port number (1-65535).
	ErrInvalidPort = errors.New("PORT must be a valid number between 1 and 65535")
)

// Config stores the validated runtime settings needed to run the application.
type Config struct {
	// APIKey is the secret access key for ExchangeRate-API (https://www.exchangerate-api.com).
	APIKey string

	// Port is the TCP port number (for example, "8080") on which the HTTP server listens.
	Port string
}

// Load reads optional settings from a local ".env" file (if one exists) and then
// validates the environment variables required by the application.
//
// If no ".env" file is found, Load logs a friendly informational notice and
// continues using the operating system's environment variables (for example,
// variables exported in a terminal or configured on a hosting platform).
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}
	return LoadFromEnv()
}

// LoadFromEnv reads and validates configuration solely from the current process's
// environment variables, without touching the filesystem.
//
// Separating LoadFromEnv() from Load() ensures unit tests can reliably simulate
// missing or custom environment variables even if a developer has a ".env" file
// sitting on their machine.
func LoadFromEnv() (*Config, error) {
	// 1. Read the required API key and trim any accidental leading/trailing spaces.
	apiKey := strings.TrimSpace(os.Getenv("API_KEY"))
	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}

	// 2. Read the optional PORT setting. Default to "8080" if omitted.
	// If a user writes ":8080" instead of "8080", strip the leading colon so
	// main.go can consistently pass ":" + cfg.Port to http.ListenAndServe.
	port := strings.TrimSpace(os.Getenv("PORT"))
	port = strings.TrimPrefix(port, ":")
	if port == "" {
		port = DefaultPort
	}

	// Verify that the port is an actual number in the valid TCP port range (1-65535).
	portNum, err := strconv.Atoi(port)
	if err != nil || portNum < 1 || portNum > 65535 {
		return nil, fmt.Errorf("%w: got %q", ErrInvalidPort, port)
	}

	return &Config{
		APIKey: apiKey,
		Port:   port,
	}, nil
}
