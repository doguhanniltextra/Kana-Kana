package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

const minPasetoSecretLength = 32

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	AppEnv          string `mapstructure:"APP_ENV"`
	AppPort         string `mapstructure:"APP_PORT"`
	DatabaseURL     string `mapstructure:"DATABASE_URL"`
	RedisURL        string `mapstructure:"REDIS_URL"`
	MeilisearchURL  string `mapstructure:"MEILISEARCH_URL"`
	MeilisearchKey  string `mapstructure:"MEILISEARCH_MASTER_KEY"`
	PasetoSecretKey string `mapstructure:"PASETO_SECRET_KEY"`
	GoogleClientID  string `mapstructure:"GOOGLE_CLIENT_ID"`
}

// Load reads environment variables (optionally from a .env file), applies defaults,
// and validates required settings.
func Load() (*Config, error) {
	// Ignore error if .env does not exist (e.g., production environments inject env vars directly).
	_ = godotenv.Load()

	v := viper.New()
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("APP_PORT", "8080")

	envKeys := []string{
		"APP_ENV",
		"APP_PORT",
		"DATABASE_URL",
		"REDIS_URL",
		"MEILISEARCH_URL",
		"MEILISEARCH_MASTER_KEY",
		"PASETO_SECRET_KEY",
		"GOOGLE_CLIENT_ID",
	}
	for _, key := range envKeys {
		if err := v.BindEnv(key); err != nil {
			return nil, fmt.Errorf("bind env %s: %w", key, err)
		}
	}
	v.AutomaticEnv()

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

// Validate checks that all required configuration values are present and well-formed.
func (c *Config) Validate() error {
	var errs []error

	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if strings.TrimSpace(c.RedisURL) == "" {
		errs = append(errs, errors.New("REDIS_URL is required"))
	}
	if len(c.PasetoSecretKey) < minPasetoSecretLength {
		errs = append(errs, fmt.Errorf("PASETO_SECRET_KEY must be at least %d bytes", minPasetoSecretLength))
	}

	return errors.Join(errs...)
}
