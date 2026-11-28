package config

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
