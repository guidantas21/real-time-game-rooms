// Demo manual do módulo eventbus. Roda contra um Redis real (REDIS_ADDR,
// padrão localhost:6379): se inscreve em "demo:room:*:in" e publica um
// evento de join, mostrando a mensagem chegando pela Subscription.
//
// Uso:
//
//	docker compose -f pkg/docker-compose.test.yml up -d
//	REDIS_ADDR=localhost:6379 go run ./pkg/cmd/eventbusdemo
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"

	"eventbus/eventbus"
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

	bus := eventbus.NewRedisBus(client)

	fmt.Println("1) Subscribe(\"demo:room:*:in\")")
	sub, err := bus.Subscribe(ctx, "demo:room:*:in")
	if err != nil {
		log.Fatalf("Subscribe() falhou: %v", err)
	}
	defer sub.Close()

	channel := "demo:room:room-1:in"
	payload := []byte(`{"type":"join","player":"alice"}`)
	fmt.Printf("2) Publish(%q, %s)\n", channel, payload)
	if err := bus.Publish(ctx, channel, payload); err != nil {
		log.Fatalf("Publish() falhou: %v", err)
	}

	fmt.Println("3) aguardando a mensagem chegar pela subscription...")
	select {
	case msg := <-sub.Channel():
		fmt.Printf("   recebido -> channel=%q payload=%s\n", msg.Channel, msg.Payload)
	case <-time.After(3 * time.Second):
		log.Fatal("timeout: nenhuma mensagem recebida em 3s")
	}

	fmt.Println("\nOK: publish -> pub/sub -> subscribe funcionando de ponta a ponta.")
}
