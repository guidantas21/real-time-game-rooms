package main

import (
	"os"
	"strconv"
	"time"
)

// Config concentra todos os parâmetros configuráveis do Serviço de Sala via
// variáveis de ambiente, com defaults seguros para rodar localmente/POC.
type Config struct {
	RedisAddr string
	HTTPAddr  string

	// SnapshotTTL define por quanto tempo o snapshot de uma sala sobrevive no
	// Redis sem atividade — suporta reconexão (ADR-002) sem manter salas
	// mortas indefinidamente em memória.
	SnapshotTTL time.Duration

	// ChallengeCountdown é o tempo entre o pedido de início do desafio e o
	// disparo sincronizado (challenge_start) para todos os jogadores da sala.
	ChallengeCountdown time.Duration

	// MinPlayersToStart evita iniciar um desafio em sala vazia/incompleta.
	MinPlayersToStart int
}

func loadConfig() Config {
	return Config{
		RedisAddr:          envOr("REDIS_ADDR", "redis:6379"),
		HTTPAddr:           envOr("HTTP_ADDR", ":8081"),
		SnapshotTTL:        envDurationOr("SNAPSHOT_TTL", 10*time.Minute),
		ChallengeCountdown: envDurationOr("CHALLENGE_COUNTDOWN", 3*time.Second),
		MinPlayersToStart:  envIntOr("MIN_PLAYERS_TO_START", 1),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envDurationOr(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func envIntOr(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
