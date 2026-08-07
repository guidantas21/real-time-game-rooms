# Motor de Salas em Tempo Real — Interface Web (POC acadêmica)

Interface web responsiva em React + TypeScript + Vite + Tailwind CSS para a POC
"Motor de Salas em Tempo Real". A aplicação apenas consome o backend existente
via **WebSocket nativo** (não há backend, banco de dados nem dados mockados aqui).

## Requisitos

- Node.js 20+
- Backend do Motor de Salas em execução

## Instalação e execução

```bash
npm install
cp .env.example .env
npm run dev
```

## Configuração do `VITE_WS_URL`

O endereço do backend vem da variável de ambiente `VITE_WS_URL`, definida em `.env`:

```
VITE_WS_URL=ws://localhost/ws
```

A conexão é aberta no formato:

```
${VITE_WS_URL}?room=<sala>&player=<jogador>
```

Após alterar o `.env`, reinicie o servidor de desenvolvimento.

## Protocolo

Envio do cliente:

```json
{ "type": "start_challenge" }
```

Eventos do servidor (exemplos):

```json
{ "type": "challenge_start", "room_id": "sala-1", "at": "2026-01-01T12:00:00Z" }
{ "error": "rate_limit_exceeded" }
```

## Funcionalidades

- Tela de entrada com validação de nome do jogador e código da sala
- Estados de conexão: Conectando, Conectado, Reconectando, Desconectado
- Reconexão automática com backoff exponencial (500 ms → 15 s)
- Nome e sala preservados na sessão do navegador
- Cronômetro regressivo até o horário de `challenge_start`
- Painel de eventos em tempo real com horário e tipo
- Tratamento visível de erros de conexão e de `rate_limit_exceeded`
