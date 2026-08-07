# Event Bus

Módulo Go standalone do componente **Event Bus** (Message Bus: Redis
Pub/Sub) do Diagrama C4 Nível 2 — distribui eventos de forma assíncrona
entre serviços (padrão Event-Driven Architecture).

Não depende de mais nada do projeto principal — é um módulo Go isolado,
pronto para testar agora e plugar em qualquer serviço depois.

## O que tem aqui

- `eventbus.Bus` — interface: `Publish(ctx, channel, payload)` e
  `Subscribe(ctx, pattern) (Subscription, error)`.
- `eventbus.Subscription` — interface: `Channel() <-chan Message` e
  `Close()`.
- `eventbus.RedisBus` — implementação em Redis Pub/Sub (produção), com
  suporte a patterns glob-style (`room:*:in`) via `PSUBSCRIBE`.

## Rodar os testes (não precisa de Redis rodando)

Os testes usam [miniredis](https://github.com/alicebob/miniredis) — um
Redis in-memory embutido, com suporte a Pub/Sub — então basta:

```bash
go test ./...       # roda tudo
go test ./... -v    # com detalhe de cada teste
```

4 testes: publish/subscribe básico, isolamento entre canais diferentes
(um subscriber de `*:out` não recebe mensagens de `*:in`), ordem de
múltiplas mensagens publicadas em sequência, e o canal fechando
corretamente depois de `Close()`.

## Rodar manualmente contra Redis de verdade

```bash
# 1. Sobe um Redis isolado (porta 6380)
docker compose up -d

# 2. Roda o demo (se inscreve, publica, mostra a mensagem chegando)
REDIS_ADDR=localhost:6380 go run ./cmd/demo

# 3. Ao terminar
docker compose down
```

Saída esperada:

```
conectado ao redis em localhost:6380

1) Subscribe("demo:room:*:in")
2) Publish("demo:room:room-1:in", {"type":"join","player":"alice"})
3) aguardando a mensagem chegar pela subscription...
   recebido -> channel="demo:room:room-1:in" payload={"type":"join","player":"alice"}

OK: publish -> pub/sub -> subscribe funcionando de ponta a ponta.
```

## Como usar no seu código

```go
import (
    "context"
    "log"

    "github.com/redis/go-redis/v9"
    "eventbus/eventbus" // ajuste o import path conforme onde colar este módulo
)

func exemplo() {
    rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
    bus := eventbus.NewRedisBus(rdb)
    ctx := context.Background()

    // Publicar
    _ = bus.Publish(ctx, "pedidos:criado", []byte(`{"id":"123"}`))

    // Assinar (pattern glob-style, ex.: "pedidos:*")
    sub, err := bus.Subscribe(ctx, "pedidos:*")
    if err != nil {
        log.Fatal(err)
    }
    defer sub.Close()

    for msg := range sub.Channel() {
        log.Printf("canal=%s payload=%s", msg.Channel, msg.Payload)
    }
}
```

Note que `Subscribe` bloqueia até o Redis confirmar a inscrição antes de
retornar — evita perder mensagens publicadas logo em seguida por causa de
uma inscrição ainda "em voo".

## Estrutura

```
eventbus/
├── go.mod
├── docker-compose.yml (Redis isolado p/ testes manuais)
├── eventbus/
│   ├── eventbus.go        # Bus interface + RedisBus
│   └── eventbus_test.go   # 4 testes (miniredis)
└── cmd/
    └── demo/main.go       # demo executável contra Redis real
```

## Integrando de volta ao projeto original (real-time-game-rooms)

No gateway e no room-service do POC, o Event Bus é usado com o padrão de
canais `room:<id>:in` (jogador → sala) e `room:<id>:out` (sala →
jogadores):

```go
bus := eventbus.NewRedisBus(rdb)

// Gateway: publica o que o jogador mandou
_ = bus.Publish(ctx, "room:"+room+":in", msg)

// Gateway: escuta o que a sala manda de volta (broadcast)
sub, _ := bus.Subscribe(ctx, "room:*:out")
for msg := range sub.Channel() {
    // repassa via WebSocket para todos os clientes da sala
}

// Room Service: escuta o que os jogadores mandam
sub, _ := bus.Subscribe(ctx, "room:*:in")

// Room Service: publica o disparo sincronizado do desafio
_ = bus.Publish(ctx, "room:"+roomID+":out", event)
```
