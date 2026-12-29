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

var (
	// ErrMissingAPIKey is returned when API_KEY is not set anywhere in the environment.
	ErrMissingAPIKey = errors.New("API_KEY environment variable is required")

	// ErrInvalidPort is returned when PORT is set to something other than a valid port number (1-65535).
	ErrInvalidPort = errors.New("PORT must be a valid number between 1 and 65535")
)

// Config stores the validated runtime settings needed to run the application.
type Config struct {
	APIKey string
	Port string
}

// If no ".env" file is found, Load logs a friendly informational notice and
// continues using the operating system's environment variables 
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}
	return LoadFromEnv()
}

// Separating LoadFromEnv() from Load() ensures unit tests can reliably simulate
// missing or custom environment variables even if  an ".env" file is available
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
