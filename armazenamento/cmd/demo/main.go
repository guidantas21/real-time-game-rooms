// Demo manual do módulo storage. Roda contra um Redis real (REDIS_ADDR,
// padrão localhost:6379) e mostra na tela o ciclo save -> load -> delete.
//
// Uso:
//
//	docker compose -f pkg/docker-compose.test.yml up -d
//	REDIS_ADDR=localhost:6379 go run ./pkg/cmd/storagedemo
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"

	"armazenamento/storage"
)

type RoomState struct {
	RoomID    string    `json:"room_id"`
	Players   []string  `json:"players"`
	UpdatedAt time.Time `json:"updated_at"`
}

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

	store := storage.NewRedisStore(client, "demo:room:state:")

	state := RoomState{
		RoomID:    "room-demo",
		Players:   []string{"alice", "bob"},
		UpdatedAt: time.Now(),
	}

	fmt.Println("1) Save() ->", state)
	if err := store.Save(ctx, state.RoomID, state, 30*time.Second); err != nil {
		log.Fatalf("Save() falhou: %v", err)
	}

	var loaded RoomState
	found, err := store.Load(ctx, state.RoomID, &loaded)
	if err != nil {
		log.Fatalf("Load() falhou: %v", err)
	}
	fmt.Printf("2) Load() -> found=%v state=%+v\n", found, loaded)

	fmt.Println("3) Delete()")
	if err := store.Delete(ctx, state.RoomID); err != nil {
		log.Fatalf("Delete() falhou: %v", err)
	}

	_, found, err = get(ctx, store, state.RoomID)
	if err != nil {
		log.Fatalf("Load() pós-delete falhou: %v", err)
	}
	fmt.Printf("4) Load() após Delete() -> found=%v (esperado: false)\n", found)
}

func get(ctx context.Context, store *storage.RedisStore, key string) (RoomState, bool, error) {
	var s RoomState
	found, err := store.Load(ctx, key, &s)
	return s, found, err
}
