import { Countdown } from "@/components/Countdown";
import { EventLog } from "@/components/EventLog";
import { StatusBadge } from "@/components/StatusBadge";
import { useGameSocket } from "@/hooks/useGameSocket";

export function Room({
  player,
  room,
  onLeave,
}: {
  player: string;
  room: string;
  onLeave: () => void;
}) {
  const { status, events, lastError, challengeAt, startChallenge, disconnect, clearError } =
    useGameSocket({ player, room, enabled: true });

  const started = challengeAt !== null;

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-5 px-4 py-6 sm:px-6 sm:py-10">
      <header className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-4 rounded-2xl border border-border bg-card p-4 sm:flex sm:flex-wrap sm:justify-between sm:p-6">
        <div className="min-w-0">
          <p className="text-xs font-semibold uppercase tracking-[0.25em] text-primary">
            Sala
          </p>
          <h1 className="truncate text-xl font-bold text-foreground sm:text-2xl">
            {room}
          </h1>
          <p className="truncate text-sm text-muted-foreground">Jogador: {player}</p>
        </div>
        <div className="flex shrink-0 flex-col items-end gap-2 sm:flex-row sm:items-center">
          <StatusBadge status={status} />
          <button
            type="button"
            onClick={() => {
              disconnect();
              onLeave();
            }}
            className="rounded-lg border border-border px-3 py-2 text-sm font-medium text-foreground transition-colors hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            Sair da sala
          </button>
        </div>
      </header>

      {lastError && (
        <div
          role="alert"
          className="flex items-start justify-between gap-4 rounded-xl border border-destructive/50 bg-destructive/10 px-4 py-3 text-sm text-destructive"
        >
          <span className="min-w-0">{lastError}</span>
          <button
            type="button"
            onClick={clearError}
            aria-label="Dispensar mensagem de erro"
            className="shrink-0 rounded px-2 font-bold focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            ×
          </button>
        </div>
      )}

      <div className="grid gap-5 lg:grid-cols-2">
        <section
          aria-label="Painel do desafio"
          className="flex flex-col items-center justify-center gap-4 rounded-2xl border border-border bg-card p-6 text-center shadow-[var(--shadow-panel)]"
        >
          <span
            className={`rounded-full px-3 py-1 text-xs font-semibold uppercase tracking-widest ${
              started
                ? "bg-primary/15 text-primary"
                : "bg-secondary text-muted-foreground"
            }`}
          >
            {started ? "Desafio iniciado" : "Aguardando desafio"}
          </span>

          {challengeAt ? (
            <Countdown at={challengeAt} />
          ) : (
            <p className="max-w-sm text-sm text-muted-foreground">
              Nenhum desafio em andamento. Inicie um desafio para que o cronômetro
              regressivo seja exibido.
            </p>
          )}

          <button
            type="button"
            onClick={startChallenge}
            disabled={status !== "connected"}
            className="w-full max-w-xs rounded-lg bg-primary px-4 py-3 text-base font-semibold text-primary-foreground transition-transform hover:brightness-110 active:scale-[0.99] disabled:cursor-not-allowed disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
          >
            Iniciar desafio
          </button>
          {status !== "connected" && (
            <p className="text-xs text-muted-foreground">
              Disponível somente quando a conexão estiver ativa.
            </p>
          )}
        </section>

        <EventLog events={events} />
      </div>
    </div>
  );
}
