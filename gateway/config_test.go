package main

import (
	"os"
	"testing"
)

func TestEnvOrUsesFallbackWhenUnset(t *testing.T) {
	const key = "TEST_HTTP_ADDR"
	os.Unsetenv(key)
	if got := envOr(key, ":8080"); got != ":8080" {
		t.Fatalf("esperava fallback ':8080', got %q", got)
	}

	os.Setenv(key, ":9090")
	defer os.Unsetenv(key)
	if got := envOr(key, ":8080"); got != ":9090" {
		t.Fatalf("esperava ':9090', got %q", got)
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	for _, key := range []string{"REDIS_ADDR", "HTTP_ADDR"} {
		os.Unsetenv(key)
	}

	cfg := loadConfig()
	if cfg.RedisAddr != "redis:6379" {
		t.Errorf("RedisAddr default incorreto: %q", cfg.RedisAddr)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HTTPAddr default incorreto: %q", cfg.HTTPAddr)
	}
}
