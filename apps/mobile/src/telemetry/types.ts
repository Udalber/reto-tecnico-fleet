/** telemetry.event.v1 — cliente mobile (SPEC-60-01). */
export type TelemetryEventV1 = {
  bus_id: string;
  ts: string;
  lat: number;
  lon: number;
  idem_key: string;
  source: "mobile";
  speed_kmh?: number;
  heading_deg?: number;
  route_id?: string;
};

export type PingStatus = "idle" | "sending" | "ok" | "queued" | "error";

export type MockCoords = {
  lat: number;
  lon: number;
  speedKmh?: number;
  headingDeg?: number;
};
