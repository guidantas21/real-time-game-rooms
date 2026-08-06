package main

import "os"

// Config concentra os parâmetros configuráveis do Gateway via variáveis de
// ambiente, com defaults seguros para rodar localmente/POC.
type Config struct {
	RedisAddr string
	HTTPAddr  string
}

func loadConfig() Config {
	return Config{
		RedisAddr: envOr("REDIS_ADDR", "redis:6379"),
		HTTPAddr:  envOr("HTTP_ADDR", ":8080"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
