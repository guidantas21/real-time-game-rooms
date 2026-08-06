package ratelimiter

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestLimiter(t *testing.T, max int64, window time.Duration) (*RedisLimiter, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("erro ao subir miniredis: %v", err)
	}
	t.Cleanup(mr.Close)

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	return NewRedisLimiter(client, "ratelimit:", max, window), mr
}

func TestRedisLimiter_AllowsUpToMax(t *testing.T) {
	limiter, _ := newTestLimiter(t, 3, time.Second)
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		allowed, err := limiter.Allow(ctx, "player-1")
		if err != nil {
			t.Fatalf("Allow() erro na requisição %d: %v", i, err)
		}
		if !allowed {
			t.Fatalf("Allow() = false na requisição %d, esperava true (max=3)", i)
		}
	}
}

func TestRedisLimiter_BlocksAfterMax(t *testing.T) {
	limiter, _ := newTestLimiter(t, 3, time.Second)
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		if _, err := limiter.Allow(ctx, "player-2"); err != nil {
			t.Fatalf("Allow() erro: %v", err)
		}
	}

	allowed, err := limiter.Allow(ctx, "player-2")
	if err != nil {
		t.Fatalf("Allow() erro: %v", err)
	}
	if allowed {
		t.Fatal("Allow() = true na 4ª requisição, esperava false (limite excedido)")
	}
}

func TestRedisLimiter_ResetsAfterWindow(t *testing.T) {
	limiter, mr := newTestLimiter(t, 2, 1*time.Second)
	ctx := context.Background()

	_, _ = limiter.Allow(ctx, "player-3")
	_, _ = limiter.Allow(ctx, "player-3")
	if allowed, _ := limiter.Allow(ctx, "player-3"); allowed {
		t.Fatal("esperava bloqueio antes da janela expirar")
	}

	// Avança o relógio simulado além da janela — o contador deve expirar
	// e liberar novas requisições, reproduzindo o comportamento real do
	// TTL no Redis.
	mr.FastForward(2 * time.Second)

	allowed, err := limiter.Allow(ctx, "player-3")
	if err != nil {
		t.Fatalf("Allow() erro: %v", err)
	}
	if !allowed {
		t.Fatal("Allow() = false após a janela expirar, esperava true")
	}
}

func TestRedisLimiter_IsolatedPerKey(t *testing.T) {
	limiter, _ := newTestLimiter(t, 1, time.Second)
	ctx := context.Background()

	if allowed, _ := limiter.Allow(ctx, "player-a"); !allowed {
		t.Fatal("player-a deveria ser permitido na primeira requisição")
	}
	// player-b tem seu próprio contador — não deve ser afetado pelo
	// consumo de player-a.
	if allowed, _ := limiter.Allow(ctx, "player-b"); !allowed {
		t.Fatal("player-b deveria ser permitido, contador é isolado por key")
	}
	if allowed, _ := limiter.Allow(ctx, "player-a"); allowed {
		t.Fatal("player-a deveria estar bloqueado na segunda requisição (max=1)")
	}
}

func TestRedisLimiter_Reset(t *testing.T) {
	limiter, _ := newTestLimiter(t, 1, time.Minute)
	ctx := context.Background()

	_, _ = limiter.Allow(ctx, "player-4")
	if allowed, _ := limiter.Allow(ctx, "player-4"); allowed {
		t.Fatal("esperava bloqueio antes do Reset()")
	}

	if err := limiter.Reset(ctx, "player-4"); err != nil {
		t.Fatalf("Reset() erro: %v", err)
	}

	if allowed, err := limiter.Allow(ctx, "player-4"); err != nil || !allowed {
		t.Fatalf("Allow() após Reset() = (%v, %v), esperava (true, nil)", allowed, err)
	}
}
