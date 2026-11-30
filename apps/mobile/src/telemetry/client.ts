import type { TelemetryEventV1 } from "./types";

export type IngestResult =
  | { ok: true; status: number }
  | {
      ok: false;
      status: number;
      kind: "auth" | "client" | "server" | "network";
      message: string;
    };

/**
 * POST único a Go ingest. No Kafka / FastAPI.
 */
export async function postTelemetry(
  baseUrl: string,
  token: string,
  event: TelemetryEventV1,
  timeoutMs = 8000,
): Promise<IngestResult> {
  if (!event.idem_key || event.idem_key.length < 8) {
    return {
      ok: false,
      status: 0,
      kind: "client",
      message: "idem_key missing — client bug",
    };
  }

  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);

  try {
    const headers: Record<string, string> = {
      "Content-Type": "application/json",
    };
    if (token) {
      headers.Authorization = `Bearer ${token}`;
    }

    const res = await fetch(`${baseUrl.replace(/\/$/, "")}/v1/telemetry`, {
      method: "POST",
      headers,
      body: JSON.stringify(event),
      signal: controller.signal,
    });

    if (res.status === 202 || res.status === 200) {
      return { ok: true, status: res.status };
    }
    if (res.status === 401 || res.status === 403) {
      return {
        ok: false,
        status: res.status,
        kind: "auth",
        message: `auth ${res.status}`,
      };
    }
    if (res.status >= 400 && res.status < 500) {
      return {
        ok: false,
        status: res.status,
        kind: "client",
        message: `client ${res.status}`,
      };
    }
    return {
      ok: false,
      status: res.status,
      kind: "server",
      message: `server ${res.status}`,
    };
  } catch (err) {
    const message = err instanceof Error ? err.message : "network error";
    return { ok: false, status: 0, kind: "network", message };
  } finally {
    clearTimeout(timer);
  }
}
