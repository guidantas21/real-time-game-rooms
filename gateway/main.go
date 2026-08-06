// Gateway WebSocket do POC 1 — Real-Time.
//
// Implementa o contêiner "WebSocket Gateway" do C4 Nível 2 (item 1.2):
// mantém as conexões persistentes com os jogadores e encaminha eventos
// entre eles e o Serviço de Sala, via Redis Pub/Sub (Event Bus). Rate
// Limiter e Broadcast (a lógica de sincronização do desafio) são
// implementados em outros componentes do sistema.
//
// O Serviço de Sala roda em processo separado (room-service). Organização
// dos arquivos:
//
//	config.go  - parâmetros de ambiente.
//	types.go   - eventos que o Gateway publica no Event Bus (join/leave).
//	hub.go     - registro em memória dos clientes conectados, por sala.
//	gateway.go - wsHandler e a entrega dos eventos de broadcast aos sockets.
//	main.go    - wiring, HTTP e ponto de entrada.
package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := loadConfig()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()

	if err := waitForRedis(ctx, rdb); err != nil {
		log.Fatalf("não foi possível conectar ao Redis em %s: %v", cfg.RedisAddr, err)
	}

	gw := newGateway(rdb, newHub())

	go func() {
		if err := gw.subscribeBroadcast(ctx); err != nil && ctx.Err() == nil {
			log.Fatalf("erro fatal na assinatura do event bus: %v", err)
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", gw.wsHandler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.Handle("/metrics", promhttp.Handler())

	server := &http.Server{Addr: cfg.HTTPAddr, Handler: mux}
	go func() {
		log.Printf("WebSocket Gateway ouvindo em %s", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("erro no servidor HTTP: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("encerrando WebSocket Gateway...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("erro ao encerrar servidor HTTP: %v", err)
	}
}

// waitForRedis tenta conectar ao Redis com retentativas, evitando que o
// Gateway morra em corrida com a inicialização do container do Redis
// (docker-compose up).
func waitForRedis(ctx context.Context, rdb *redis.Client) error {
	const (
		attempts = 10
		delay    = 500 * time.Millisecond
	)
	var err error
	for i := 0; i < attempts; i++ {
		if err = rdb.Ping(ctx).Err(); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
	return err
}
