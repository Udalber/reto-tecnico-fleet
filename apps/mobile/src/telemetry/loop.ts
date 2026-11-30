import { getConfig } from "../config/env";
import { drainQueue } from "../offline/drain";
import { offlineQueue } from "../offline/queue";
import { postTelemetry } from "./client";
import { buildTelemetryEvent, mockCoordsBogota } from "./event";
import type { PingStatus, TelemetryEventV1 } from "./types";

export type LoopCallbacks = {
  onStatus: (status: PingStatus, detail?: string) => void;
  onLastOk: (event: TelemetryEventV1, at: Date) => void;
  onQueueCount: (n: number) => void;
  /** Si true, fuerza encolar sin intentar red (toggle offline demo). */
  forceOffline?: () => boolean;
};

/**
 * Loop foreground ~3s: mock coords → POST Go; fallo → cola; éxito → drain.
 */
export function startPingLoop(cb: LoopCallbacks): () => void {
  const cfg = getConfig();
  let stopped = false;
  let inFlight = false;
  let authBlocked = false;
  let timer: ReturnType<typeof setInterval> | null = null;

  const tick = async () => {
    if (stopped || inFlight || authBlocked) return;
    inFlight = true;
    try {
      const coords = mockCoordsBogota();
      const event = buildTelemetryEvent(cfg.busId, coords);

      if (cb.forceOffline?.()) {
        await offlineQueue.enqueue(event);
        cb.onQueueCount(offlineQueue.count());
        cb.onStatus("queued", "offline toggle");
        return;
      }

      if (!cfg.ingestToken) {
        authBlocked = true;
        cb.onStatus("error", "INGEST_TOKEN vacío");
        return;
      }

      cb.onStatus("sending");
      const res = await postTelemetry(cfg.goIngestBaseUrl, cfg.ingestToken, event);

      if (res.ok) {
        cb.onLastOk(event, new Date());
        cb.onStatus("ok");
        const drain = await drainQueue(cfg.goIngestBaseUrl, cfg.ingestToken);
        cb.onQueueCount(offlineQueue.count());
        if (drain.stopped) {
          authBlocked = true;
          cb.onStatus("error", "401 en drain — revisar token");
        }
        return;
      }

      if (res.kind === "auth") {
        authBlocked = true;
        cb.onStatus("error", res.message);
        return;
      }

      if (res.kind === "client") {
        cb.onStatus("error", res.message);
        return;
      }

      await offlineQueue.enqueue(event);
      cb.onQueueCount(offlineQueue.count());
      cb.onStatus("queued", res.message);
    } finally {
      inFlight = false;
    }
  };

  void offlineQueue.load().then(() => cb.onQueueCount(offlineQueue.count()));
  void tick();
  timer = setInterval(() => {
    void tick();
  }, cfg.pingIntervalMs);

  return () => {
    stopped = true;
    if (timer) clearInterval(timer);
  };
}
