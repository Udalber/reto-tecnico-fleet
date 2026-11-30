import AsyncStorage from "@react-native-async-storage/async-storage";

import type { TelemetryEventV1 } from "../telemetry/types";

const STORAGE_KEY = "fleet.offline.queue.v1";

/** Cap documentado (SPEC-60-02): overflow = drop oldest. */
export const QUEUE_CAP = 1000;

export type QueueItemStatus = "pending" | "sending" | "acked" | "failed";

export type QueueItem = {
  id: string;
  payload: TelemetryEventV1;
  created_at: string;
  attempts: number;
  status: QueueItemStatus;
};

/**
 * Cola offline MVP: memoria + AsyncStorage (JSON).
 * SQLite (expo-sqlite) queda como upgrade documentado en README;
 * AsyncStorage cubre demo sin native module pesado.
 */
export class OfflineQueue {
  private items: QueueItem[] = [];
  private loaded = false;

  async load(): Promise<void> {
    if (this.loaded) return;
    try {
      const raw = await AsyncStorage.getItem(STORAGE_KEY);
      if (raw) {
        const parsed = JSON.parse(raw) as QueueItem[];
        this.items = Array.isArray(parsed) ? parsed : [];
      }
    } catch {
      this.items = [];
    }
    this.loaded = true;
  }

  private async persist(): Promise<void> {
    const live = this.items.filter((i) => i.status !== "acked");
    this.items = live;
    await AsyncStorage.setItem(STORAGE_KEY, JSON.stringify(this.items));
  }

  count(): number {
    return this.items.filter((i) => i.status === "pending" || i.status === "sending")
      .length;
  }

  async enqueue(payload: TelemetryEventV1): Promise<QueueItem> {
    await this.load();
    const item: QueueItem = {
      id: `${payload.idem_key}`,
      payload,
      created_at: new Date().toISOString(),
      attempts: 0,
      status: "pending",
    };
    this.items.push(item);
    while (this.items.length > QUEUE_CAP) {
      this.items.shift();
      console.warn("[offline] queue overflow — dropped oldest");
    }
    await this.persist();
    return item;
  }

  /** FIFO pending items (idem_key intacta al reintentar). */
  async pending(): Promise<QueueItem[]> {
    await this.load();
    return this.items.filter((i) => i.status === "pending");
  }

  async markSending(id: string): Promise<void> {
    const item = this.items.find((i) => i.id === id);
    if (!item) return;
    item.status = "sending";
    item.attempts += 1;
    await this.persist();
  }

  async markAcked(id: string): Promise<void> {
    this.items = this.items.filter((i) => i.id !== id);
    await this.persist();
  }

  async markFailed(id: string): Promise<void> {
    const item = this.items.find((i) => i.id === id);
    if (!item) return;
    item.status = "failed";
    await this.persist();
  }

  async requeuePending(id: string): Promise<void> {
    const item = this.items.find((i) => i.id === id);
    if (!item) return;
    item.status = "pending";
    await this.persist();
  }
}

export const offlineQueue = new OfflineQueue();
