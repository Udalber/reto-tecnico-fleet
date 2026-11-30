import type { MockCoords, TelemetryEventV1 } from "./types";

function randomNonce(len = 8): string {
  const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789";
  let out = "";
  for (let i = 0; i < len; i += 1) {
    out += alphabet[Math.floor(Math.random() * alphabet.length)];
  }
  return out;
}

/**
 * Construye evento v1. Siempre genera idem_key (nunca se envía sin ella).
 * Formato: `{bus_id}:{ts}:{nonce}` — no regenerar al reintentar el mismo ping.
 */
export function buildTelemetryEvent(
  busId: string,
  coords: MockCoords,
  ts: Date = new Date(),
): TelemetryEventV1 {
  const tsIso = ts.toISOString();
  const idem = `${busId}:${tsIso}:${randomNonce()}`;
  const event: TelemetryEventV1 = {
    bus_id: busId,
    ts: tsIso,
    lat: coords.lat,
    lon: coords.lon,
    idem_key: idem.length > 128 ? idem.slice(0, 128) : idem,
    source: "mobile",
  };
  if (coords.speedKmh != null) event.speed_kmh = coords.speedKmh;
  if (coords.headingDeg != null) event.heading_deg = coords.headingDeg;
  return event;
}

/** Coords mock Bogotá (sin GPS real en MVP stub). */
export function mockCoordsBogota(noise = 0.002): MockCoords {
  return {
    lat: 4.711 + (Math.random() - 0.5) * noise,
    lon: -74.0721 + (Math.random() - 0.5) * noise,
    speedKmh: Math.round(Math.random() * 40 * 10) / 10,
    headingDeg: Math.round(Math.random() * 360 * 10) / 10,
  };
}
