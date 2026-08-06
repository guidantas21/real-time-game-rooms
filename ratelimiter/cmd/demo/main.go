// Demo manual do módulo ratelimiter. Roda contra um Redis real
// (REDIS_ADDR, padrão localhost:6379) e dispara 5 requisições com um
// limite de 3 por segundo, mostrando quais são permitidas/bloqueadas.
//
// Uso:
//
//	docker compose -f pkg/docker-compose.test.yml up -d
//	REDIS_ADDR=localhost:6379 go run ./pkg/cmd/ratelimiterdemo
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"

	"ratelimiter/ratelimiter"
)

func main() {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	ctx := context.Background()
	client := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer client.Close()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("não foi possível conectar ao redis em %s: %v", redisAddr, err)
	}
	fmt.Printf("conectado ao redis em %s\n\n", redisAddr)

	const max = 3
	limiter := ratelimiter.NewRedisLimiter(client, "demo:ratelimit:", max, time.Second)
	_ = limiter.Reset(ctx, "player-demo") // garante estado limpo em reruns

	fmt.Printf("limite: %d requisições/segundo por jogador\n\n", max)
	for i := 1; i <= 5; i++ {
		allowed, err := limiter.Allow(ctx, "player-demo")
		if err != nil {
			log.Fatalf("Allow() falhou: %v", err)
		}
		status := "BLOQUEADO"
		if allowed {
			status = "permitido"
		}
		fmt.Printf("requisição %d -> %s\n", i, status)
	}

	fmt.Println("\naguardando 1s para a janela expirar...")
	time.Sleep(1100 * time.Millisecond)

	allowed, err := limiter.Allow(ctx, "player-demo")
	if err != nil {
		log.Fatalf("Allow() falhou: %v", err)
	}
	fmt.Printf("requisição pós-janela -> permitido=%v (esperado: true)\n", allowed)
}
