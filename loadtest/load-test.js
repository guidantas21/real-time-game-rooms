import { check } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';
import ws from 'k6/ws';

// Cada execução representa um patamar de carga (100, 500 ou 1.000 jogadores).
// Exemplos:
//   VUS=100 HOLD_MS=30000 docker compose --profile loadtest run --rm k6
//   VUS=1000 HOLD_MS=60000 docker compose --profile loadtest run --rm k6
const vus = Number(__ENV.VUS || 100);
const roomCount = Number(__ENV.ROOM_COUNT || 25);
const holdMs = Number(__ENV.HOLD_MS || 45000);
const challengeDelayMs = Number(__ENV.CHALLENGE_DELAY_MS || 15000);
const roomPrefix = __ENV.ROOM_PREFIX || 'load-room';

const connectionSuccess = new Rate('websocket_connection_success');
const challengeReceived = new Rate('challenge_event_received');
const challengeLatency = new Trend('challenge_broadcast_latency', true);
const invalidMessages = new Counter('invalid_server_messages');

export const options = {
  scenarios: {
    real_time_rooms: {
      executor: 'per-vu-iterations',
      vus,
      iterations: 1,
      maxDuration: `${holdMs + challengeDelayMs + 15000}ms`,
      gracefulStop: '5s',
    },
  },
  thresholds: {
    websocket_connection_success: ['rate>0.99'],
    challenge_event_received: ['rate>0.995'],
    challenge_broadcast_latency: ['p(95)<200'],
    checks: ['rate>0.99'],
  },
};

export default function () {
  const roomIndex = (__VU - 1) % roomCount;
  // Prefixo configurável evita que execuções consecutivas reutilizem a mesma
  // sala durante validações rápidas de integração.
  const room = `${roomPrefix}-${roomIndex}`;
  const player = `player-${__VU}`;
  const isLeader = __VU <= roomCount;
  const url = `ws://nginx/ws?room=${room}&player=${player}`;
  let receivedChallenge = false;

  const response = ws.connect(url, { tags: { room } }, function (socket) {
    socket.on('open', () => {
      if (isLeader) {
        // Aguarda os jogadores conectarem e evita que cada VU inicie o desafio.
        socket.setTimeout(() => {
          socket.send(JSON.stringify({ type: 'start_challenge' }));
        }, challengeDelayMs);
      }
    });

    socket.on('message', (raw) => {
      let event;
      try {
        event = JSON.parse(raw);
      } catch (_) {
        invalidMessages.add(1);
        return;
      }

      if (event.type !== 'challenge_start') return;

      const valid = check(event, {
        'evento pertence a sala correta': (value) => value.room_id === room,
        'evento possui horario valido': (value) => !Number.isNaN(Date.parse(value.at)),
      });

      if (valid && !receivedChallenge) {
        receivedChallenge = true;
        // O servidor agenda o desafio para 3 s depois; a diferença em relacao ao
        // campo "at" mede a entrega do broadcast, sem incluir essa espera intencional.
        challengeLatency.add(Math.max(0, Date.now() - Date.parse(event.at)));
      }
    });

    socket.setTimeout(() => {
      challengeReceived.add(receivedChallenge);
      socket.close();
    }, holdMs);
  });

  const connected = response && response.status === 101;
  connectionSuccess.add(connected);
  check(response, {
    'conexao WebSocket estabelecida': (result) => result && result.status === 101,
  });
}
