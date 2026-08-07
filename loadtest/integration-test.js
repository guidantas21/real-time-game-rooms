import { check } from 'k6';
import { Rate, Trend } from 'k6/metrics';
import ws from 'k6/ws';

// Valida o fluxo completo Gateway -> Redis Pub/Sub -> Serviço de Sala ->
// Gateway, além de garantir que um evento não vaze para outra sala.
const eventDelivery = new Rate('expected_challenge_delivery');
const roomIsolation = new Rate('room_isolation');
const deliveryLatency = new Trend('challenge_broadcast_latency', true);

export const options = {
  scenarios: {
    two_rooms: {
      executor: 'per-vu-iterations',
      vus: 3,
      iterations: 1,
      maxDuration: '15s',
      gracefulStop: '3s',
    },
  },
  thresholds: {
    expected_challenge_delivery: ['rate==1'],
    room_isolation: ['rate==1'],
    challenge_broadcast_latency: ['p(95)<200'],
    checks: ['rate==1'],
  },
};

export default function () {
  const testRun = __ENV.TEST_RUN || 'default';
  const isTargetRoom = __VU <= 2;
  const room = isTargetRoom ? `integration-a-${testRun}` : `integration-b-${testRun}`;
  const player = `integration-player-${__VU}-${testRun}`;
  let receivedExpectedEvent = false;
  let receivedUnexpectedEvent = false;

  const response = ws.connect(
    `ws://nginx/ws?room=${room}&player=${player}`,
    { tags: { room } },
    (socket) => {
      socket.on('open', () => {
        if (__VU === 1) {
          socket.setTimeout(() => {
            socket.send(JSON.stringify({ type: 'start_challenge' }));
          }, 1000);
        }
      });

      socket.on('message', (raw) => {
        let event;
        try {
          event = JSON.parse(raw);
        } catch (_) {
          return;
        }
        if (event.type !== 'challenge_start') return;

        if (isTargetRoom && event.room_id === room) {
          receivedExpectedEvent = true;
          deliveryLatency.add(Math.max(0, Date.now() - Date.parse(event.at)));
        } else {
          receivedUnexpectedEvent = true;
        }
      });

      socket.setTimeout(() => {
        eventDelivery.add(isTargetRoom ? receivedExpectedEvent : !receivedUnexpectedEvent);
        roomIsolation.add(!receivedUnexpectedEvent);
        socket.close();
      }, 6000);
    },
  );

  check(response, {
    'conexão WebSocket estabelecida': (result) => result && result.status === 101,
  });
}
