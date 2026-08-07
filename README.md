# Arena em Tempo Real — POC 1

POC de um sistema de salas de jogo em tempo real. A interface criada no Lovable foi integrada a um backend Go com WebSocket, Redis, NGINX e testes de carga em k6.

## Arquitetura

```text
Navegador (interface React, :5173)
        │ WebSocket /ws?room=...&player=...
        ▼
NGINX (:80) ──► Gateway Go ──► Redis Pub/Sub ──► Serviço de Sala Go
                    ▲                 │                    │
                    └──── broadcast ◄─┴────────────────────┘
                                      │
                               snapshots de sala (TTL 10 min)
```

| Componente | Responsabilidade |
| --- | --- |
| Interface React | Entrada na sala, estado de conexão, contagem regressiva e log de eventos. |
| NGINX | Ponto de entrada HTTP/WebSocket e descoberta dinâmica dos gateways no Docker. |
| Gateway Go | Mantém os sockets, limita 20 mensagens/s por jogador e entrega os broadcasts. |
| Redis | Event Bus (Pub/Sub), rate limiter e snapshots temporários das salas. |
| Serviço de Sala Go | Registra jogadores, agenda o desafio e publica o evento sincronizado. |

## Executar

Pré-requisito: Docker Desktop em execução.

```powershell
docker compose up -d --build --wait
docker compose ps
```

Todos os serviços devem aparecer como `healthy`. Em seguida, abra:

- Interface: http://localhost:5173
- Saúde do backend: http://localhost/healthz
- Métricas do gateway: http://localhost/metrics

Na interface, informe um identificador de sala e de jogador. Ao iniciar o desafio, o Serviço de Sala agenda o evento para três segundos depois e todos os participantes da mesma sala recebem o mesmo `challenge_start`.

Para encerrar o ambiente:

```powershell
docker compose down
```

O Redis deste POC é efêmero; `down` descarta os snapshots de teste.

## Testes reproduzíveis

Os scripts ficam em `loadtest/`. O teste de carga mantém cada WebSocket aberto por 30 s; o p95 de broadcast mede a diferença entre o horário agendado no evento e a chegada no cliente. Portanto, ele não inclui os três segundos intencionais de contagem regressiva.

```powershell
# Carga: altere VUS e ROOM_COUNT para 100, 500 ou 1000.
docker compose --profile loadtest run --rm `
  -e VUS=1000 -e ROOM_COUNT=50 -e HOLD_MS=30000 -e CHALLENGE_DELAY_MS=15000 k6

# Integração e isolamento de salas.
docker compose --profile loadtest run --rm --entrypoint k6 `
  -e TEST_RUN=manual k6 run /scripts/integration-test.js

# Rate limit: 25 mensagens rápidas para o mesmo jogador.
docker compose --profile loadtest run --rm --entrypoint k6 `
  k6 run /scripts/rate-limit-test.js
```

Para verificar a escala horizontal do gateway:

```powershell
docker compose up -d --scale gateway=3 --wait
# execute o teste de integração
docker compose up -d --scale gateway=1 --wait
```

O relatório com os resultados e limitações está em [RELATORIO_FINAL_DE_TESTES.md](RELATORIO_FINAL_DE_TESTES.md).
