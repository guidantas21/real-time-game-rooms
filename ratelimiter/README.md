# Rate Limiter

Módulo Go standalone do componente **Rate Limiter** (Middleware + Redis)
do Diagrama C4 Nível 2 — aplica limites de requisição por chave (ex.:
jogador, IP, usuário) usando contadores com TTL, protegendo serviços de
sobrecarga.

Não depende de mais nada do projeto principal — é um módulo Go isolado,
pronto para testar agora e plugar em qualquer serviço depois.

## O que tem aqui

- `ratelimiter.Limiter` — interface: `Allow(ctx, key) (bool, error)` e
  `Reset(ctx, key) error`.
- `ratelimiter.RedisLimiter` — implementação em Redis (produção), usando
  o padrão `INCR` + `EXPIRE` (contador de janela fixa).

## Rodar os testes (não precisa de Redis rodando)

Os testes usam [miniredis](https://github.com/alicebob/miniredis) — um
Redis in-memory embutido — então basta:

```bash
go test ./...       # roda tudo
go test ./... -v    # com detalhe de cada teste
```

5 testes: permite até o limite, bloqueia acima do limite, libera depois
que a janela expira, contadores isolados por chave (um jogador bloqueado
não afeta outro) e `Reset()` manual.

## Rodar manualmente contra Redis de verdade

```bash
# 1. Sobe um Redis isolado (porta 6380)
docker compose up -d

# 2. Roda o demo (dispara 5 requisições com limite de 3/s)
REDIS_ADDR=localhost:6380 go run ./cmd/demo

# 3. Ao terminar
docker compose down
```

Saída esperada:

```
conectado ao redis em localhost:6380

limite: 3 requisições/segundo por jogador

requisição 1 -> permitido
requisição 2 -> permitido
requisição 3 -> permitido
requisição 4 -> BLOQUEADO
requisição 5 -> BLOQUEADO

aguardando 1s para a janela expirar...
requisição pós-janela -> permitido=true (esperado: true)
```

## Como usar no seu código

```go
import (
    "context"
    "net/http"
    "time"

    "github.com/redis/go-redis/v9"
    "ratelimiter/ratelimiter" // ajuste o import path conforme onde colar este módulo
)

func exemplo() {
    rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

    // até 20 requisições por segundo, por chave
    limiter := ratelimiter.NewRedisLimiter(rdb, "ratelimit:", 20, time.Second)
    ctx := context.Background()

    allowed, err := limiter.Allow(ctx, "player-123")
    if err != nil {
        // trate o erro (ex.: Redis indisponível) — decida se falha
        // aberto (permite) ou fechado (bloqueia) conforme sua política
    }
    if !allowed {
        // devolva 429, ou {"error": "rate_limit_exceeded"} num WebSocket
    }
}
```

Como middleware HTTP:

```go
func rateLimitMiddleware(limiter ratelimiter.Limiter, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        key := r.RemoteAddr // ou o ID do usuário autenticado
        allowed, err := limiter.Allow(r.Context(), key)
        if err != nil || !allowed {
            http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

**Nota sobre concorrência**: o `INCR` seguido de `EXPIRE` não é atômico —
na pior das hipóteses (corrida entre as duas chamadas na primeira
requisição da janela) a janela pode ser estendida em alguns milissegundos.
Aceitável para a maioria dos casos; se precisar de atomicidade estrita,
seria necessário um script Lua (`EVAL`) fazendo as duas operações em uma
única chamada ao Redis.

## Estrutura

```
ratelimiter/
├── go.mod
├── docker-compose.yml (Redis isolado p/ testes manuais)
├── ratelimiter/
│   ├── ratelimiter.go        # Limiter interface + RedisLimiter
│   └── ratelimiter_test.go   # 5 testes (miniredis)
└── cmd/
    └── demo/main.go          # demo executável contra Redis real
```

## Integrando de volta ao projeto original (real-time-game-rooms)

No gateway do POC, o Rate Limiter protege o Serviço de Sala de sobrecarga
(ADR-003), limitando cada jogador a 20 mensagens/segundo:

```go
limiter := ratelimiter.NewRedisLimiter(rdb, "ratelimit:", 20, time.Second)

// dentro do loop de leitura de mensagens do WebSocket:
allowed, err := limiter.Allow(ctx, playerID)
if err != nil {
    log.Println("erro no rate limiter:", err)
} else if !allowed {
    conn.WriteJSON(map[string]string{"error": "rate_limit_exceeded"})
    continue
}
```
