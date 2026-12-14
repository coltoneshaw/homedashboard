// Package config reads the process configuration from the environment.
//
// Environment only, no config file: the same binary runs under air, in a
// container and in CI, and the environment is the one input all three share.
// Every variable is read here and nowhere else, so this file is the complete
// list of what the process can be told.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config is the validated process configuration.
type Config struct {
	// DatabaseURL is the Postgres DSN. Required.
	DatabaseURL string
	// ListenAddr is where the HTTP server binds.
	ListenAddr string
	// LogFormat is "text" for a terminal or "json" for a log pipeline.
	LogFormat string
	// MigrateOnStart applies pending migrations before serving. Off in the
	// development loop (air restarts on every save, and a server that migrates
	// on boot turns an unfinished migration into an applied one) and on in
	// deployments.
	MigrateOnStart bool
	// ShutdownTimeout bounds how long in-flight requests get to finish.
	ShutdownTimeout time.Duration
}

// ErrNoDatabaseURL is returned when DATABASE_URL is unset.
var ErrNoDatabaseURL = errors.New("config: DATABASE_URL is required")

// FromEnv reads and validates the configuration.
func FromEnv() (Config, error) {
	cfg := Config{
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		ListenAddr:      getenv("LISTEN_ADDR", "127.0.0.1:8080"),
		LogFormat:       getenv("LOG_FORMAT", "text"),
		ShutdownTimeout: 15 * time.Second,
	}
	if cfg.DatabaseURL == "" {
		return Config{}, ErrNoDatabaseURL
	}
	if cfg.LogFormat != "text" && cfg.LogFormat != "json" {
		return Config{}, fmt.Errorf("config: LOG_FORMAT must be text or json, got %q", cfg.LogFormat)
	}
	migrate, err := parseBool("MIGRATE_ON_START", false)
	if err != nil {
		return Config{}, err
	}
	cfg.MigrateOnStart = migrate
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// parseBool refuses a value it cannot read rather than treating it as false:
// MIGRATE_ON_START=ture silently meaning "no" is how a deploy ships without its
// schema.
func parseBool(key string, fallback bool) (bool, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || raw == "" {
		return fallback, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("config: %s: %w", key, err)
	}
	return v, nil
}
