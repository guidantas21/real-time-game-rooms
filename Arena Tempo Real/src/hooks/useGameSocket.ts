import { useCallback, useEffect, useRef, useState } from "react";

export type ConnectionStatus =
  | "idle"
  | "connecting"
  | "connected"
  | "reconnecting"
  | "disconnected";

export interface ChallengeStartMessage {
  type: "challenge_start";
  room_id: string;
  at: string;
}

export interface GenericServerMessage {
  type: string;
  [key: string]: unknown;
}

export interface ServerErrorMessage {
  error: string;
  [key: string]: unknown;
}

export type ServerMessage =
  | ChallengeStartMessage
  | GenericServerMessage
  | ServerErrorMessage;

export interface ClientMessage {
  type: "start_challenge";
}

export interface GameEvent {
  id: string;
  at: number;
  type: string;
  level: "info" | "error" | "system";
  payload?: unknown;
}

export interface UseGameSocketOptions {
  room: string;
  player: string;
  enabled: boolean;
}

const MAX_EVENTS = 200;
const BASE_DELAY = 500;
const MAX_DELAY = 15000;

function isErrorMessage(m: ServerMessage): m is ServerErrorMessage {
  return typeof (m as ServerErrorMessage).error === "string";
}

function isChallengeStart(m: ServerMessage): m is ChallengeStartMessage {
  return (m as GenericServerMessage).type === "challenge_start";
}

export function useGameSocket({ room, player, enabled }: UseGameSocketOptions) {
  const [status, setStatus] = useState<ConnectionStatus>("idle");
  const [events, setEvents] = useState<GameEvent[]>([]);
  const [lastError, setLastError] = useState<string | null>(null);
  const [challengeAt, setChallengeAt] = useState<string | null>(null);

  const socketRef = useRef<WebSocket | null>(null);
  const attemptRef = useRef(0);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const closedByUserRef = useRef(false);

  const pushEvent = useCallback(
    (type: string, level: GameEvent["level"], payload?: unknown) => {
      setEvents((prev) =>
        [
          {
            id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
            at: Date.now(),
            type,
            level,
            payload,
          },
          ...prev,
        ].slice(0, MAX_EVENTS),
      );
    },
    [],
  );

  const connect = useCallback(() => {
    if (typeof window === "undefined") return;
    const base = import.meta.env["VITE_WS_URL"] as string | undefined;
    if (!base) {
      setStatus("disconnected");
      setLastError(
        "VITE_WS_URL não configurada. Defina a variável de ambiente e reinicie o servidor.",
      );
      return;
    }

    const url = `${base}?room=${encodeURIComponent(room)}&player=${encodeURIComponent(player)}`;
    setStatus(attemptRef.current === 0 ? "connecting" : "reconnecting");

    let ws: WebSocket;
    try {
      ws = new WebSocket(url);
    } catch {
      setLastError("Não foi possível abrir a conexão WebSocket.");
      scheduleReconnect();
      return;
    }
    socketRef.current = ws;

    ws.onopen = () => {
      attemptRef.current = 0;
      setStatus("connected");
      setLastError(null);
      pushEvent("connection_open", "system");
    };

    ws.onmessage = (evt) => {
      let data: ServerMessage;
      try {
        data = JSON.parse(evt.data as string) as ServerMessage;
      } catch {
        pushEvent("mensagem_invalida", "error", evt.data);
        return;
      }

      if (isErrorMessage(data)) {
        const msg =
          data.error === "rate_limit_exceeded"
            ? "Muitas mensagens enviadas. Aguarde um instante antes de tentar novamente."
            : `Erro do servidor: ${data.error}`;
        setLastError(msg);
        pushEvent(data.error, "error", data);
        return;
      }

      if (isChallengeStart(data)) {
        setChallengeAt(data.at);
      }
      pushEvent((data as GenericServerMessage).type ?? "evento", "info", data);
    };

    ws.onerror = () => {
      pushEvent("connection_error", "error");
    };

    ws.onclose = () => {
      socketRef.current = null;
      pushEvent("connection_closed", "system");
      if (closedByUserRef.current) {
        setStatus("disconnected");
        return;
      }
      scheduleReconnect();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [room, player, pushEvent]);

  const scheduleReconnect = useCallback(() => {
    const attempt = attemptRef.current++;
    const delay = Math.min(BASE_DELAY * 2 ** attempt, MAX_DELAY);
    setStatus("reconnecting");
    if (timerRef.current) clearTimeout(timerRef.current);
    timerRef.current = setTimeout(() => {
      if (!closedByUserRef.current) connect();
    }, delay);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [connect]);

  useEffect(() => {
    if (!enabled || !room || !player) return;
    closedByUserRef.current = false;
    attemptRef.current = 0;
    connect();

    return () => {
      closedByUserRef.current = true;
      if (timerRef.current) clearTimeout(timerRef.current);
      socketRef.current?.close();
      socketRef.current = null;
      setStatus("idle");
    };
  }, [enabled, room, player, connect]);

  const startChallenge = useCallback(() => {
    const ws = socketRef.current;
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      setLastError("Sem conexão com o servidor. Aguarde a reconexão.");
      return;
    }
    const message: ClientMessage = { type: "start_challenge" };
    ws.send(JSON.stringify(message));
    pushEvent("start_challenge_enviado", "system", message);
  }, [pushEvent]);

  const disconnect = useCallback(() => {
    closedByUserRef.current = true;
    if (timerRef.current) clearTimeout(timerRef.current);
    socketRef.current?.close();
    socketRef.current = null;
    setStatus("disconnected");
  }, []);

  const clearError = useCallback(() => setLastError(null), []);

  return {
    status,
    events,
    lastError,
    challengeAt,
    startChallenge,
    disconnect,
    clearError,
  };
}
