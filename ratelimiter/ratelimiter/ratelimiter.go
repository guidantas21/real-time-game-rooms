// Package ratelimiter implementa o container "Rate Limiter" do Diagrama
// C4 Nível 2 (Middleware + Redis) — aplica limites de requisição por
// jogador/nó usando contadores com TTL, protegendo o Serviço de Sala de
// sobrecarga (ADR-003, mitigação de risco de GC sob pressão).
package ratelimiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Limiter é o contrato do módulo Rate Limiter.
type Limiter interface {
	// Allow registra uma requisição para key e retorna true se ela está
	// dentro do limite, ou false se o limite foi excedido para a janela
	// atual.
	Allow(ctx context.Context, key string) (bool, error)

	// Reset limpa o contador de key, liberando o limite imediatamente
	// (útil em testes ou para desbloquear um jogador manualmente).
	Reset(ctx context.Context, key string) error
}

// RedisLimiter é a implementação de produção do Limiter, usando o padrão
// INCR + EXPIRE no Redis (contador de janela fixa).
type RedisLimiter struct {
	client *redis.Client
	prefix string
	max    int64
	window time.Duration
}

// NewRedisLimiter cria um RedisLimiter que permite até max requisições
// por key a cada window. Ex.: NewRedisLimiter(rdb, "ratelimit:", 20, time.Second)
// reproduz o limite de 20 msgs/s por jogador descrito no README do gateway.
func NewRedisLimiter(client *redis.Client, prefix string, max int64, window time.Duration) *RedisLimiter {
	return &RedisLimiter{client: client, prefix: prefix, max: max, window: window}
}

func (l *RedisLimiter) key(k string) string {
	return l.prefix + k
}

func (l *RedisLimiter) Allow(ctx context.Context, key string) (bool, error) {
	rk := l.key(key)

	count, err := l.client.Incr(ctx, rk).Result()
	if err != nil {
		return false, fmt.Errorf("ratelimiter: erro no incr do redis: %w", err)
	}
	if count == 1 {
		// Primeira requisição da janela: arma o TTL. Uma corrida aqui
		// (entre o INCR e o EXPIRE) na pior das hipóteses estende a
		// janela em alguns ms — aceitável para o escopo do POC; para
		// atomicidade estrita seria necessário um script Lua.
		if err := l.client.Expire(ctx, rk, l.window).Err(); err != nil {
			return false, fmt.Errorf("ratelimiter: erro no expire do redis: %w", err)
		}
	}

	return count <= l.max, nil
}

func (l *RedisLimiter) Reset(ctx context.Context, key string) error {
	if err := l.client.Del(ctx, l.key(key)).Err(); err != nil {
		return fmt.Errorf("ratelimiter: erro ao resetar contador: %w", err)
	}
	return nil
}

var _ Limiter = (*RedisLimiter)(nil)
