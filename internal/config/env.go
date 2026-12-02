package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment string
}

var environments = map[string]bool{
	"debug": true,
	"test":  true,
	"stage": true,
	"prod":  true,
}

func Load() (*Config, error) {
	// CLI argument takes precedence over APP_ENV.
	envArg, err := getEnvArgument()
	if err != nil {
		return nil, err
	}

	if envArg != "" {
		if err := os.Setenv("APP_ENV", envArg); err != nil {
			return nil, err
		}
	}

	// Service-specific file first, root file second.
	paths := []string{
		".env",
	}

	var existing []string

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			existing = append(existing, path)
		} else if !os.IsNotExist(err) {
			// If the reason of error is other than "file not found", we log it and return.
			return nil, fmt.Errorf("checking env file %s: %w", path, err)
		}
	}

	// Missing files are completely fine.
	if len(existing) > 0 {
		if err := godotenv.Load(existing...); err != nil {
			return nil, fmt.Errorf("loading environment files: %w", err)
		}
	}

	// Default environment.
	environment := strings.ToLower(strings.TrimSpace(
		os.Getenv("APP_ENV"),
	))

	if environment == "" {
		environment = "debug"
		if err := os.Setenv("APP_ENV", environment); err != nil {
			return nil, err
		}
	}

	if !environments[environment] {
		return nil, fmt.Errorf("invalid APP_ENV: %s", environment)
	}

	return &Config{
		Environment: environment,
	}, nil
}

// GetEnvOrDefault returns the fallback if the variable is missing or empty.
func GetEnvOrDefault(key, fallback string) string {
	value := os.Getenv(key)

	if strings.TrimSpace(value) == "" {
		return fallback
	}

	return value
}

// GetRequired returns an error if the variable is missing or empty.
func GetRequired(key string) string {
	value := os.Getenv(key)

	if strings.TrimSpace(value) == "" {
		log.Fatalf("missing required environment variable: %s", key)
	}

	return value
}

// Supports --env=debug and --env debug.
func getEnvArgument() (string, error) {
	args := os.Args[1:]

	for i, arg := range args {
		if val, ok := strings.CutPrefix(arg, "--env="); ok {
			return strings.TrimSpace(val), nil
		}

		if arg == "--env" {
			if i+1 >= len(args) {
				return "", fmt.Errorf("--env requires a value")
			}

			return strings.TrimSpace(args[i+1]), nil
		}
	}

	return "", nil
}
