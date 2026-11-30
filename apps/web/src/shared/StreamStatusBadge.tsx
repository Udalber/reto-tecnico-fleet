import type { StreamStatus } from "../api/types";

const LABELS: Record<StreamStatus, string> = {
  idle: "idle",
  connecting: "connecting",
  live: "live",
  error: "error",
};

export function StreamStatusBadge({ status }: { status: StreamStatus }) {
  return (
    <span className={`stream-badge stream-badge--${status}`} title="Estado del stream SSE">
      SSE: {LABELS[status]}
    </span>
  );
}
