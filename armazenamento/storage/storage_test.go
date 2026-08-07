package storage

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// RoomState espelha o struct usado no room-service, só para exercitar o
// Store com um payload realista nos testes.
type RoomState struct {
	RoomID    string   `json:"room_id"`
	Players   []string `json:"players"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newTestRedisStore(t *testing.T) (*RedisStore, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("erro ao subir miniredis: %v", err)
	}
	t.Cleanup(mr.Close)

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	return NewRedisStore(client, "room:state:"), mr
}

func TestRedisStore_SaveAndLoad(t *testing.T) {
	store, _ := newTestRedisStore(t)
	ctx := context.Background()

	want := RoomState{RoomID: "room-1", Players: []string{"alice", "bob"}}
	if err := store.Save(ctx, "room-1", want, 10*time.Minute); err != nil {
		t.Fatalf("Save() erro: %v", err)
	}

	var got RoomState
	found, err := store.Load(ctx, "room-1", &got)
	if err != nil {
		t.Fatalf("Load() erro: %v", err)
	}
	if !found {
		t.Fatal("Load() found = false, esperava true")
	}
	if got.RoomID != want.RoomID || len(got.Players) != 2 {
		t.Fatalf("Load() = %+v, esperava %+v", got, want)
	}
}

func TestRedisStore_LoadNotFound(t *testing.T) {
	store, _ := newTestRedisStore(t)
	ctx := context.Background()

	var got RoomState
	found, err := store.Load(ctx, "sala-inexistente", &got)
	if err != nil {
		t.Fatalf("Load() erro inesperado: %v", err)
	}
	if found {
		t.Fatal("Load() found = true para chave inexistente")
	}
}

func TestRedisStore_TTLExpira(t *testing.T) {
	store, mr := newTestRedisStore(t)
	ctx := context.Background()

	if err := store.Save(ctx, "room-2", RoomState{RoomID: "room-2"}, 1*time.Minute); err != nil {
		t.Fatalf("Save() erro: %v", err)
	}

	// Simula a passagem do tempo além do TTL — cobre o comportamento
	// central do ADR-002 (salas encerradas expiram automaticamente).
	mr.FastForward(2 * time.Minute)

	var got RoomState
	found, err := store.Load(ctx, "room-2", &got)
	if err != nil {
		t.Fatalf("Load() erro: %v", err)
	}
	if found {
		t.Fatal("Load() found = true após o TTL expirar")
	}
}

func TestRedisStore_Delete(t *testing.T) {
	store, _ := newTestRedisStore(t)
	ctx := context.Background()

	_ = store.Save(ctx, "room-3", RoomState{RoomID: "room-3"}, time.Minute)
	if err := store.Delete(ctx, "room-3"); err != nil {
		t.Fatalf("Delete() erro: %v", err)
	}

	var got RoomState
	found, _ := store.Load(ctx, "room-3", &got)
	if found {
		t.Fatal("Load() found = true após Delete()")
	}
}

func TestRedisStore_Prefix(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("erro ao subir miniredis: %v", err)
	}
	defer mr.Close()
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()

	store := NewRedisStore(client, "room:state:")
	ctx := context.Background()
	_ = store.Save(ctx, "room-4", RoomState{RoomID: "room-4"}, time.Minute)

	// A chave real no Redis deve ter o prefixo aplicado, permitindo que
	// outros módulos (ex.: rate limiter) usem o mesmo Redis sem colisão.
	if !mr.Exists("room:state:room-4") {
		t.Fatal("chave esperada com prefixo não encontrada no redis")
	}
}

func TestRedisStore_Ping(t *testing.T) {
	store, mr := newTestRedisStore(t)
	if err := store.Ping(context.Background()); err != nil {
		t.Fatalf("Ping() erro: %v", err)
	}
	mr.Close()
	if err := store.Ping(context.Background()); err == nil {
		t.Fatal("Ping() deveria falhar com o redis fechado")
	}
}

func TestMemoryStore_SaveLoadDelete(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	want := RoomState{RoomID: "mem-1", Players: []string{"carol"}}
	if err := store.Save(ctx, "mem-1", want, 0); err != nil {
		t.Fatalf("Save() erro: %v", err)
	}

	var got RoomState
	found, err := store.Load(ctx, "mem-1", &got)
	if err != nil || !found || got.RoomID != "mem-1" {
		t.Fatalf("Load() = (%+v, %v, %v), esperava dado salvo", got, found, err)
	}

	if err := store.Delete(ctx, "mem-1"); err != nil {
		t.Fatalf("Delete() erro: %v", err)
	}
	if _, found, _ = getShim(store, ctx, "mem-1"); found {
		t.Fatal("chave ainda encontrada após Delete()")
	}
}

// getShim evita repetir o dest var nos testes acima.
func getShim(store *MemoryStore, ctx context.Context, key string) (RoomState, bool, error) {
	var v RoomState
	found, err := store.Load(ctx, key, &v)
	return v, found, err
}

func TestMemoryStore_TTLExpira(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()
	_ = store.Save(ctx, "mem-2", RoomState{RoomID: "mem-2"}, 10*time.Millisecond)

	time.Sleep(30 * time.Millisecond)

	var got RoomState
	found, err := store.Load(ctx, "mem-2", &got)
	if err != nil {
		t.Fatalf("Load() erro: %v", err)
	}
	if found {
		t.Fatal("Load() found = true após TTL expirar no MemoryStore")
	}
}
