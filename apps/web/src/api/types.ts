/** Contratos alineados a buses.position.v1 / buses.list.v1 (SPEC-10-03). */

export type MotionStatus = "moving" | "stopped" | "unknown";

export interface BusPosition {
  bus_id: string;
  lat: number;
  lon: number;
  updated_at: string;
  motion_status: MotionStatus;
  speed_kmh: number | null;
  heading_deg: number | null;
  stopped_since: string | null;
  route_id: string | null;
}

export interface BusList {
  generated_at: string;
  buses: BusPosition[];
}

/** Respuesta happy-path SPEC-40-03 (cuando el agente exista). */
export interface AgentQueryResponse {
  answer: string;
  tool_traces?: unknown[];
}

export interface AgentErrorBody {
  error?: string;
  detail?: string;
}

export type StreamStatus = "idle" | "connecting" | "live" | "error";
