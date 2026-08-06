// Serviço de Sala do POC 1 — Real-Time.
//
// Responsável pelo ciclo de vida das salas, estado dos jogadores e regras de
// sincronização (item 3.3), consumindo eventos do Gateway via Redis Pub/Sub
// (Event Bus) e persistindo snapshots em Redis para suportar reconexão
// (ADR-002). O disparo sincronizado do desafio (broadcast.go) garante que
// todos os jogadores da sala recebam o evento de início ao mesmo tempo.
//
// Organização dos arquivos:
//
//	config.go     - parâmetros de ambiente.
//	types.go      - RoomState, fases do ciclo de vida e eventos do Event Bus.
//	snapshot.go   - persistência do estado da sala no Redis (ADR-002).
//	eventbus.go   - assinatura/publicação no Redis Pub/Sub.
//	room.go       - RoomManager: lifecycle e regras de sincronização.
//	broadcast.go  - publicação dos eventos de sincronização/disparo do desafio.
//	main.go       - wiring, HTTP e ponto de entrada.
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

	snapshots := newSnapshotStore(rdb, cfg.SnapshotTTL)
	bus := newEventBus(rdb)
	rooms := newRoomManager(cfg, snapshots, bus)

	// Consome os eventos do Gateway (join, leave, start_challenge, ...) em
	// uma goroutine dedicada; cada evento é aplicado ao estado da sala e,
	// quando aplicável, dispara a sincronização do desafio.
	go func() {
		handler := func(ctx context.Context, roomID string, evt InboundEvent) {
			if err := rooms.HandleInbound(ctx, roomID, evt); err != nil {
				log.Printf("sala %s: erro ao processar evento %q: %v", roomID, evt.Type, err)
			}
		}
		if err := bus.Subscribe(ctx, handler); err != nil && ctx.Err() == nil {
			log.Fatalf("erro fatal na assinatura do event bus: %v", err)
		}
	}()

	server := newHTTPServer(cfg.HTTPAddr)
	go func() {
		log.Printf("Serviço de Sala ouvindo em %s", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("erro no servidor HTTP: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("encerrando Serviço de Sala...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("erro ao encerrar servidor HTTP: %v", err)
	}
}

func newHTTPServer(addr string) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.Handle("/metrics", promhttp.Handler())
	return &http.Server{Addr: addr, Handler: mux}
}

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
