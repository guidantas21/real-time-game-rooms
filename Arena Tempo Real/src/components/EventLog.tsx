import type { GameEvent } from "@/hooks/useGameSocket";

const LEVEL_STYLES: Record<GameEvent["level"], string> = {
  info: "border-accent/40 text-accent",
  error: "border-destructive/50 text-destructive",
  system: "border-border text-muted-foreground",
};

export function EventLog({ events }: { events: GameEvent[] }) {
  return (
    <section
      aria-label="Painel de eventos em tempo real"
      className="flex min-h-0 flex-col rounded-xl border border-border bg-card p-4 sm:p-5"
    >
      <h2 className="text-sm font-semibold uppercase tracking-widest text-muted-foreground">
        Eventos em tempo real
      </h2>
      <ul
        aria-live="polite"
        className="mt-3 max-h-[22rem] space-y-2 overflow-y-auto pr-1"
        tabIndex={0}
      >
        {events.length === 0 && (
          <li className="rounded-lg border border-dashed border-border p-4 text-sm text-muted-foreground">
            Nenhum evento recebido ainda.
          </li>
        )}
        {events.map((e) => (
          <li
            key={e.id}
            className={`flex items-start gap-3 rounded-lg border bg-secondary/50 px-3 py-2 text-sm ${LEVEL_STYLES[e.level]}`}
          >
            <time
              className="shrink-0 font-mono text-xs text-muted-foreground"
              dateTime={new Date(e.at).toISOString()}
            >
              {new Date(e.at).toLocaleTimeString("pt-BR")}
            </time>
            <span className="min-w-0 break-words font-medium">{e.type}</span>
          </li>
        ))}
      </ul>
    </section>
  );
}
