import type { ConnectionStatus } from "@/hooks/useGameSocket";

const MAP: Record<
  ConnectionStatus,
  { label: string; dot: string; text: string; pulse: boolean }
> = {
  idle: {
    label: "Desconectado",
    dot: "bg-muted-foreground",
    text: "text-muted-foreground",
    pulse: false,
  },
  connecting: {
    label: "Conectando",
    dot: "bg-warning",
    text: "text-warning",
    pulse: true,
  },
  connected: {
    label: "Conectado",
    dot: "bg-success",
    text: "text-success",
    pulse: false,
  },
  reconnecting: {
    label: "Reconectando",
    dot: "bg-warning",
    text: "text-warning",
    pulse: true,
  },
  disconnected: {
    label: "Desconectado",
    dot: "bg-destructive",
    text: "text-destructive",
    pulse: false,
  },
};

export function StatusBadge({ status }: { status: ConnectionStatus }) {
  const s = MAP[status];
  return (
    <span
      role="status"
      aria-live="polite"
      className="inline-flex shrink-0 items-center gap-2 rounded-full border border-border bg-secondary px-3 py-1.5 text-sm font-medium"
    >
      <span
        aria-hidden="true"
        className={`h-2.5 w-2.5 rounded-full ${s.dot} ${s.pulse ? "animate-pulse" : ""}`}
      />
      <span className={s.text}>{s.label}</span>
    </span>
  );
}
