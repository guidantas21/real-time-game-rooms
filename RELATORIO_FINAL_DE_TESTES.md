# Relatório Final de Testes — POC 1: Arena em Tempo Real

**Data:** 06/08/2026 (BRT; os logs dos containers usam UTC)  
**Status:** aprovado para apresentação como POC acadêmico

## 1. Escopo e ambiente

Foram testados a interface React, NGINX, Gateway WebSocket em Go, Redis e o Serviço de Sala em Go, executados localmente com Docker Compose. O cenário padrão usa uma réplica do gateway; a integração também foi validada com três réplicas. A carga foi gerada por k6 no mesmo ambiente Docker.

Os health checks do Compose confirmaram, antes dos testes finais, Redis, Serviço de Sala, Gateway, NGINX e interface como `healthy`. A interface respondeu HTTP 200 em `http://localhost:5173` e o endpoint de saúde respondeu HTTP 200 em `http://localhost/healthz`.

Este é um ensaio de POC em uma única máquina. Não representa latência de rede WAN, tolerância a falha de máquina ou um SLA de produção.

## 2. Estratégia e critérios

O script `loadtest/load-test.js` cria um WebSocket por VU, distribui os clientes em salas e mantém as conexões abertas por 30 s. Um líder por sala solicita o início do desafio após 15 s. O Serviço de Sala agenda o desafio para três segundos depois.

O indicador `challenge_broadcast_latency` calcula a diferença entre o campo `at` do evento e sua recepção pelo cliente. Assim, ele mede a entrega sincronizada do broadcast, sem contabilizar os três segundos de contagem regressiva que são comportamento funcional intencional.

Critérios automáticos:

| Indicador | Critério |
| --- | --- |
| Conexão WebSocket | sucesso > 99% |
| Entrega do desafio | sucesso > 99,5% |
| Latência de broadcast | p95 < 200 ms |
| Checks de protocolo | sucesso > 99% |

## 3. Resultados de carga finais

Todas as execuções abaixo usaram a versão corrigida e uma réplica do gateway.

| Jogadores | Salas | Conexões | Eventos entregues | p95 broadcast | p95 abertura WS | Resultado |
| ---: | ---: | ---: | ---: | ---: | ---: | --- |
| 100 | 10 | 100% | 100% | 4 ms | 12,63 ms | Aprovado |
| 500 | 25 | 100% | 100% | 8 ms | 223,20 ms | Aprovado |
| 1.000 | 50 | 100% | 100% | 5 ms | 252,92 ms | Aprovado |

O requisito de latência de evento em tempo real foi atendido em todos os patamares, com ampla margem abaixo de 200 ms. A abertura de muitas conexões em rajada é registrada separadamente: chega a p95 de 252,92 ms em 1.000 VUs. Não houve falhas de conexão, mas essa métrica deve ser otimizada caso o requisito futuro também imponha 200 ms para o handshake.

## 4. Integração, estado e resiliência

| Caso | Resultado |
| --- | --- |
| Duas pessoas na sala A e uma na sala B | 100% de conexões, entrega esperada e isolamento de sala; p95 de 2 ms. |
| Snapshot de reconexão | O Redis armazenou os dois jogadores da sala A e TTL ativo de aproximadamente 10 min. |
| Rate limiting | 25 mensagens imediatas de um jogador geraram `rate_limit_exceeded`; critério atendido em 100%. |
| Recriação do gateway | NGINX voltou a responder `/healthz` com 200 e uma nova sessão WebSocket recebeu o desafio. |
| Três gateways | Integração, isolamento e snapshot passaram com p95 de 2 ms. |

## 5. Falha encontrada, correção e trade-off

Durante o teste de 500 jogadores, a entrega p95 chegou a 2,52 s, embora 100% dos eventos tenham sido entregues. O Gateway enviava cada mensagem de uma sala de modo serial; clientes lentos podiam atrasar os demais.

**Correção aplicada:** o Gateway agora copia os participantes da sala, faz o fan-out concorrente e espera a conclusão para preservar a ordem entre broadcasts. Cada conexão possui mutex de escrita e deadline de 2 s, evitando escrita simultânea entre broadcast e resposta de rate limit. Após a correção, o mesmo patamar alcançou p95 de 8 ms e 100% de entrega.

Também foi identificada uma janela de indisponibilidade quando um container de gateway era recriado. O NGINX passou a resolver dinamicamente o nome do serviço Docker a cada segundo, marcar destinos falhos rapidamente e tentar outro upstream.

**Trade-off:** a resolução dinâmica do NGINX OSS não pode ser combinada com `ip_hash`. A afinidade por IP foi removida em favor da recuperação automática. A consistência funcional da sala é mantida pelo Redis: todos os gateways assinam os eventos Pub/Sub e o estado da sala é persistido como snapshot. Em produção, a afinidade por sala pode ser recuperada com um balanceador/rendezvous hashing dedicado.

## 6. Limitações e próximos passos

- O Redis está sem AOF e sem réplica; o estado é adequado ao POC, não à durabilidade de produção.
- O identificador de jogador vem da query string; autenticação e identidade assinada são necessárias para impedir evasão de rate limit.
- O cliente reconecta o socket, mas ainda não solicita nem restaura visualmente o snapshot completo da sala.
- O fan-out concorrente cria uma goroutine por destinatário. Para salas muito grandes, recomenda-se fila de saída por cliente, backpressure e limites por sala.
- `CheckOrigin` do WebSocket está permissivo e deve ser restringido aos domínios autorizados em produção.
- A carga foi concentrada em uma máquina Docker; falta teste de endurance e teste distribuído entre máquinas.

## 7. Evidências e reprodução

Os scripts de teste são versionados em `loadtest/`; os resumos JSON gerados em `test-results/` ficam fora do versionamento por serem artefatos de execução. Para reproduzir, siga os comandos do [README.md](README.md).

## Conclusão

O POC atende aos cenários funcionais, de integração, resiliência básica e carga de até 1.000 jogadores simulados. As falhas encontradas durante o processo foram corrigidas e retestadas. A recomendação é apresentar o projeto como **POC aprovado**, explicitando os trade-offs e limitações listados acima.
