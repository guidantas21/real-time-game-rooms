import { useEffect, useState } from "react";

function diff(target: number) {
  return Math.max(0, target - Date.now());
}

function format(ms: number) {
  const total = Math.ceil(ms / 1000);
  const m = Math.floor(total / 60)
    .toString()
    .padStart(2, "0");
  const s = (total % 60).toString().padStart(2, "0");
  return `${m}:${s}`;
}

export function Countdown({ at }: { at: string }) {
  const target = new Date(at).getTime();
  const [remaining, setRemaining] = useState(() => diff(target));

  useEffect(() => {
    setRemaining(diff(target));
    const id = setInterval(() => setRemaining(diff(target)), 250);
    return () => clearInterval(id);
  }, [target]);

  if (Number.isNaN(target)) {
    return (
      <p className="text-sm text-muted-foreground">
        Horário do desafio inválido recebido do servidor.
      </p>
    );
  }

  const running = remaining > 0;

  return (
    <div className="flex flex-col items-center gap-2 py-2">
      <span className="text-xs font-medium uppercase tracking-[0.2em] text-muted-foreground">
        {running ? "O desafio começa em" : "Desafio em andamento"}
      </span>
      <span
        aria-live="polite"
        className={`font-mono text-5xl font-bold tabular-nums sm:text-6xl ${
          running ? "text-primary" : "text-accent"
        }`}
      >
        {running ? format(remaining) : "00:00"}
      </span>
      <span className="text-xs text-muted-foreground">
        Início previsto: {new Date(target).toLocaleTimeString("pt-BR")}
      </span>
    </div>
  );
}
