import { useState, type FormEvent } from "react";

export interface JoinValues {
  player: string;
  room: string;
}

export function JoinForm({
  initial,
  onJoin,
}: {
  initial: JoinValues;
  onJoin: (values: JoinValues) => void;
}) {
  const [player, setPlayer] = useState(initial.player);
  const [room, setRoom] = useState(initial.room);
  const [errors, setErrors] = useState<{ player?: string; room?: string }>({});

  function submit(e: FormEvent) {
    e.preventDefault();
    const next: { player?: string; room?: string } = {};
    if (!player.trim()) next.player = "Informe o nome do jogador.";
    else if (player.trim().length < 2)
      next.player = "O nome deve ter ao menos 2 caracteres.";
    if (!room.trim()) next.room = "Informe o código da sala.";
    else if (!/^[A-Za-z0-9_-]{2,32}$/.test(room.trim()))
      next.room = "Use de 2 a 32 caracteres: letras, números, hífen ou sublinhado.";

    setErrors(next);
    if (Object.keys(next).length > 0) return;
    onJoin({ player: player.trim(), room: room.trim() });
  }

  const field =
    "w-full rounded-lg border border-input bg-secondary/60 px-4 py-3 text-base text-foreground placeholder:text-muted-foreground focus:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background";

  return (
    <form
      onSubmit={submit}
      noValidate
      className="w-full max-w-md rounded-2xl border border-border bg-card p-6 shadow-[var(--shadow-panel)] sm:p-8"
    >
      <p className="text-xs font-semibold uppercase tracking-[0.25em] text-primary">
        Motor de salas em tempo real
      </p>
      <h1 className="mt-2 text-2xl font-bold text-foreground sm:text-3xl">
        Entrar em uma sala
      </h1>
      <p className="mt-2 text-sm text-muted-foreground">
        Informe seu nome e o código da sala para conectar ao servidor de desafios.
      </p>

      <div className="mt-6 space-y-5">
        <div>
          <label htmlFor="player" className="text-sm font-medium text-foreground">
            Nome do jogador
          </label>
          <input
            id="player"
            name="player"
            value={player}
            onChange={(e) => setPlayer(e.target.value)}
            placeholder="Ex.: ana.silva"
            autoComplete="nickname"
            aria-invalid={!!errors.player}
            aria-describedby={errors.player ? "player-error" : undefined}
            className={`mt-2 ${field}`}
          />
          {errors.player && (
            <p id="player-error" role="alert" className="mt-2 text-sm text-destructive">
              {errors.player}
            </p>
          )}
        </div>

        <div>
          <label htmlFor="room" className="text-sm font-medium text-foreground">
            Código da sala
          </label>
          <input
            id="room"
            name="room"
            value={room}
            onChange={(e) => setRoom(e.target.value)}
            placeholder="Ex.: sala-01"
            aria-invalid={!!errors.room}
            aria-describedby={errors.room ? "room-error" : undefined}
            className={`mt-2 ${field}`}
          />
          {errors.room && (
            <p id="room-error" role="alert" className="mt-2 text-sm text-destructive">
              {errors.room}
            </p>
          )}
        </div>

        <button
          type="submit"
          className="w-full rounded-lg bg-primary px-4 py-3 text-base font-semibold text-primary-foreground transition-transform hover:brightness-110 active:scale-[0.99] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
        >
          Conectar
        </button>
      </div>
    </form>
  );
}
