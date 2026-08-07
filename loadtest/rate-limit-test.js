import { check } from 'k6';
import { Rate } from 'k6/metrics';
import ws from 'k6/ws';

const rateLimitEnforced = new Rate('rate_limit_enforced');

export const options = {
  vus: 1,
  iterations: 1,
  thresholds: {
    rate_limit_enforced: ['rate==1'],
    checks: ['rate>0.99'],
  },
};

export default function () {
  const player = `rate-test-${Date.now()}`;
  const url = `ws://nginx/ws?room=rate-limit-test&player=${player}`;
  let limitObserved = false;

  const response = ws.connect(url, {}, function (socket) {
    socket.on('open', () => {
      // O Gateway aceita no maximo 20 mensagens por segundo por jogador.
      for (let i = 0; i < 25; i += 1) {
        socket.send(JSON.stringify({ type: 'heartbeat', sequence: i }));
      }
    });

    socket.on('message', (raw) => {
      try {
        const event = JSON.parse(raw);
        if (event.error === 'rate_limit_exceeded') {
          limitObserved = true;
          rateLimitEnforced.add(true);
          socket.close();
        }
      } catch (_) {
        // A validacao de protocolo e coberta pelo teste de integracao.
      }
    });

    socket.setTimeout(() => {
      if (!limitObserved) rateLimitEnforced.add(false);
      socket.close();
    }, 5000);
  });

  check(response, {
    'conexao para teste de limite estabelecida': (result) => result && result.status === 101,
  });
}
