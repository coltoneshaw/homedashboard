package config

import (
	"errors"
	"testing"
)

func TestFromEnvRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := FromEnv(); !errors.Is(err, ErrNoDatabaseURL) {
		t.Fatalf("want ErrNoDatabaseURL, got %v", err)
	}
}

func TestFromEnvDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("LISTEN_ADDR", "")
	t.Setenv("LOG_FORMAT", "")
	t.Setenv("MIGRATE_ON_START", "")
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:8080" || cfg.LogFormat != "text" || cfg.MigrateOnStart {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestFromEnvRefusesAnUnreadableBool(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("MIGRATE_ON_START", "ture")
	if _, err := FromEnv(); err == nil {
		t.Fatal("want an error for an unreadable MIGRATE_ON_START")
	}
}

func TestFromEnvRefusesAnUnknownLogFormat(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("LOG_FORMAT", "yaml")
	if _, err := FromEnv(); err == nil {
		t.Fatal("want an error for LOG_FORMAT=yaml")
	}
}
