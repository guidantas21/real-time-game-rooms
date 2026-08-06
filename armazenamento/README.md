# Armazenamento

Módulo Go standalone do componente **Armazenamento** (Database: Redis) do
Diagrama C4 Nível 2 — guarda snapshots de estado com TTL (usado
originalmente para persistir o estado da sala, com expiração automática
de salas encerradas).

Não depende de mais nada do projeto principal — é um módulo Go isolado,
pronto para testar agora e plugar em qualquer serviço depois.

## O que tem aqui

- `storage.Store` — interface: `Save`, `Load`, `Delete`, `Ping`.
- `storage.RedisStore` — implementação em Redis (produção).
- `storage.MemoryStore` — implementação in-memory (para testar código que
  depende de `Store` sem precisar nem de Redis nem de miniredis).

## Rodar os testes (não precisa de Redis rodando)

Os testes usam [miniredis](https://github.com/alicebob/miniredis) — um
Redis in-memory embutido — então basta:

```bash
go test ./...       # roda tudo
go test ./... -v    # com detalhe de cada teste
```

8 testes: save/load, chave inexistente, TTL expirando (ADR-002: salas
encerradas expiram automaticamente), delete, prefixo de chaves, ping, e
os equivalentes para o `MemoryStore`.

## Rodar manualmente contra Redis de verdade

```bash
# 1. Sobe um Redis isolado (porta 6380)
docker compose up -d

# 2. Roda o demo (mostra save -> load -> delete no terminal)
REDIS_ADDR=localhost:6380 go run ./cmd/demo

# 3. Ao terminar
docker compose down
```

Saída esperada:

```
conectado ao redis em localhost:6380

1) Save() -> {room-demo [alice bob] 2026-...}
2) Load() -> found=true state={RoomID:room-demo Players:[alice bob] ...}
3) Delete()
4) Load() após Delete() -> found=false (esperado: false)
```

## Como usar no seu código

```go
import (
    "context"
    "time"

    "github.com/redis/go-redis/v9"
    "armazenamento/storage" // ajuste o import path conforme onde colar este módulo
)

func exemplo() {
    rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
    store := storage.NewRedisStore(rdb, "minha-app:") // prefixo evita colisão de chaves

    type Pedido struct {
        ID    string
        Total float64
    }

    ctx := context.Background()
    _ = store.Save(ctx, "pedido-123", Pedido{ID: "pedido-123", Total: 99.90}, 10*time.Minute)

    var p Pedido
    found, _ := store.Load(ctx, "pedido-123", &p)
    _ = found
}
```

Qualquer struct serializável em JSON funciona como valor — não é
específico para "sala de jogo", apesar de o exemplo em `cmd/demo` usar
esse domínio.

## Estrutura

```
armazenamento/
├── go.mod
├── docker-compose.yml (Redis isolado p/ testes manuais)
├── storage/
│   ├── storage.go        # Store interface + RedisStore
│   ├── memory.go         # MemoryStore
│   └── storage_test.go   # 8 testes (miniredis)
└── cmd/
    └── demo/main.go      # demo executável contra Redis real
```

## Integrando de volta ao projeto original (real-time-game-rooms)

Se você quiser plugar este módulo de volta no `room-service` do projeto
POC, o `RoomState` original é:

```go
type RoomState struct {
    RoomID      string    `json:"room_id"`
    Players     []string  `json:"players"`
    ChallengeAt time.Time `json:"challenge_at,omitempty"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

E o uso seria:

```go
store := storage.NewRedisStore(rdb, "room:state:")
_ = store.Save(ctx, roomID, state, 10*time.Minute)
found, _ := store.Load(ctx, roomID, &state)
```
