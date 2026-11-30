import { postTelemetry } from "../telemetry/client";
import { offlineQueue, type QueueItem } from "./queue";

export type DrainOutcome =
  | { stopped: false; drained: number; remaining: number }
  | { stopped: true; reason: "auth"; remaining: number };

/**
 * Drena FIFO con concurrencia 1 (MVP).
 * 401 → para drain, no vacía cola.
 * 400 → failed (no reencolar).
 * 5xx/network → vuelve a pending.
 */
export async function drainQueue(
  baseUrl: string,
  token: string,
  maxItems = 50,
): Promise<DrainOutcome> {
  const pending = await offlineQueue.pending();
  let drained = 0;

  for (const item of pending.slice(0, maxItems)) {
    const result = await sendOne(baseUrl, token, item);
    if (result === "auth") {
      return {
        stopped: true,
        reason: "auth",
        remaining: offlineQueue.count(),
      };
    }
    if (result === "acked") drained += 1;
  }

  return {
    stopped: false,
    drained,
    remaining: offlineQueue.count(),
  };
}

async function sendOne(
  baseUrl: string,
  token: string,
  item: QueueItem,
): Promise<"acked" | "auth" | "retry" | "failed"> {
  await offlineQueue.markSending(item.id);
  const res = await postTelemetry(baseUrl, token, item.payload);

  if (res.ok) {
    await offlineQueue.markAcked(item.id);
    return "acked";
  }
  if (res.kind === "auth") {
    await offlineQueue.requeuePending(item.id);
    return "auth";
  }
  if (res.kind === "client") {
    await offlineQueue.markFailed(item.id);
    return "failed";
  }
  await offlineQueue.requeuePending(item.id);
  return "retry";
}
