import { createFileRoute } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { JoinForm, type JoinValues } from "@/components/JoinForm";
import { Room } from "@/components/Room";

export const Route = createFileRoute("/")({
  head: () => ({
    meta: [
      { title: "Motor de Salas em Tempo Real — Entrar em uma sala" },
      {
        name: "description",
        content:
          "Interface da POC acadêmica Motor de Salas em Tempo Real: entre em uma sala, inicie desafios e acompanhe eventos via WebSocket.",
      },
      { property: "og:title", content: "Motor de Salas em Tempo Real" },
      {
        property: "og:description",
        content:
          "Entre em uma sala, inicie desafios e acompanhe eventos em tempo real via WebSocket.",
      },
      { property: "og:type", content: "website" },
      { name: "twitter:card", content: "summary_large_image" },
    ],
  }),
  component: Index,
});

const STORAGE_KEY = "motor-salas:sessao";

function Index() {
  const [values, setValues] = useState<JoinValues>({ player: "", room: "" });
  const [joined, setJoined] = useState(false);
  const [hydrated, setHydrated] = useState(false);

  useEffect(() => {
    try {
      const raw = sessionStorage.getItem(STORAGE_KEY);
      if (raw) setValues(JSON.parse(raw) as JoinValues);
    } catch {
      /* ignora sessão inválida */
    }
    setHydrated(true);
  }, []);

  function handleJoin(next: JoinValues) {
    setValues(next);
    try {
      sessionStorage.setItem(STORAGE_KEY, JSON.stringify(next));
    } catch {
      /* armazenamento indisponível */
    }
    setJoined(true);
  }

  return (
    <main
      className="min-h-screen bg-background"
      style={{ backgroundImage: "var(--surface-glow)" }}
    >
      {joined ? (
        <Room
          player={values.player}
          room={values.room}
          onLeave={() => setJoined(false)}
        />
      ) : (
        <div className="flex min-h-screen items-center justify-center px-4 py-10">
          {hydrated && <JoinForm initial={values} onJoin={handleJoin} />}
        </div>
      )}
    </main>
  );
}
