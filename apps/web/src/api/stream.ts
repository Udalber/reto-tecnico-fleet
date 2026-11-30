import type { BusList, BusPosition, StreamStatus } from "./types";
import { getApiBaseUrl } from "./client";

const BACKOFF_MS = [1000, 2000, 5000, 10000, 15000] as const;

export interface PositionStreamHandlers {
  onStatus: (status: StreamStatus) => void;
  onSnapshot: (buses: BusPosition[], generatedAt: string) => void;
  onParseError?: () => void;
}

/**
 * SSE a GET /v1/stream/positions.
 * FastAPI MVP emite `event: snapshot` con body buses.list.v1.
 * Reconexión con backoff 1s→2s→5s→10s→15s (cap).
 */
export function openPositionStream(handlers: PositionStreamHandlers): () => void {
  let es: EventSource | null = null;
  let closed = false;
  let attempt = 0;
  let timer: ReturnType<typeof setTimeout> | null = null;

  const clearTimer = () => {
    if (timer !== null) {
      clearTimeout(timer);
      timer = null;
    }
  };

  const connect = () => {
    if (closed) return;
    clearTimer();
    if (es) {
      es.close();
      es = null;
    }

    handlers.onStatus("connecting");
    const url = `${getApiBaseUrl()}/v1/stream/positions`;
    es = new EventSource(url);

    es.addEventListener("snapshot", (ev: MessageEvent<string>) => {
      if (closed) return;
      try {
        const listing = JSON.parse(ev.data) as BusList;
        attempt = 0;
        handlers.onStatus("live");
        handlers.onSnapshot(listing.buses ?? [], listing.generated_at);
      } catch {
        handlers.onParseError?.();
      }
    });

    // Compat: si algún día emiten position como message default
    es.onmessage = (ev: MessageEvent<string>) => {
      if (closed) return;
      try {
        const data = JSON.parse(ev.data) as BusPosition | BusList;
        if ("buses" in data && Array.isArray(data.buses)) {
          attempt = 0;
          handlers.onStatus("live");
          handlers.onSnapshot(data.buses, data.generated_at);
        } else if ("bus_id" in data) {
          attempt = 0;
          handlers.onStatus("live");
          handlers.onSnapshot([data], data.updated_at);
        }
      } catch {
        handlers.onParseError?.();
      }
    };

    es.onerror = () => {
      if (closed) return;
      handlers.onStatus("error");
      if (es) {
        es.close();
        es = null;
      }
      const delay = BACKOFF_MS[Math.min(attempt, BACKOFF_MS.length - 1)];
      attempt += 1;
      timer = setTimeout(connect, delay);
    };
  };

  connect();

  return () => {
    closed = true;
    clearTimer();
    if (es) {
      es.close();
      es = null;
    }
    handlers.onStatus("idle");
  };
}
