import type { AgentErrorBody, AgentQueryResponse, BusList } from "./types";

function apiBase(): string {
  const raw = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8000";
  return raw.replace(/\/$/, "");
}

export function getApiBaseUrl(): string {
  return apiBase();
}

export class ApiError extends Error {
  readonly status: number;
  readonly body: unknown;

  constructor(message: string, status: number, body: unknown = null) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.body = body;
  }
}

export async function fetchBuses(): Promise<BusList> {
  let res: Response;
  try {
    res = await fetch(`${apiBase()}/v1/buses`, {
      headers: { Accept: "application/json" },
    });
  } catch {
    throw new ApiError("No se pudo contactar a FastAPI", 0);
  }

  if (!res.ok) {
    let body: unknown = null;
    try {
      body = await res.json();
    } catch {
      /* ignore */
    }
    throw new ApiError(`Error al listar buses (${res.status})`, res.status, body);
  }

  return (await res.json()) as BusList;
}

export type AgentQueryResult =
  | { ok: true; data: AgentQueryResponse }
  | { ok: false; status: number; message: string; waiver: boolean };

export async function postAgentQuery(question: string): Promise<AgentQueryResult> {
  let res: Response;
  try {
    res = await fetch(`${apiBase()}/v1/agent/query`, {
      method: "POST",
      headers: {
        Accept: "application/json",
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ question }),
    });
  } catch {
    return {
      ok: false,
      status: 0,
      message: "No se pudo contactar a FastAPI",
      waiver: false,
    };
  }

  if (res.status === 501) {
    let detail = "Agente LangChain no disponible (waiver LLM).";
    try {
      const body = (await res.json()) as AgentErrorBody;
      if (body.detail) detail = body.detail;
    } catch {
      /* keep default */
    }
    return {
      ok: false,
      status: 501,
      message: `Agente no implementado (501): ${detail}`,
      waiver: true,
    };
  }

  if (!res.ok) {
    let detail = `Error del agente (${res.status})`;
    try {
      const body = (await res.json()) as AgentErrorBody;
      if (body.detail) detail = body.detail;
    } catch {
      /* keep default */
    }
    return { ok: false, status: res.status, message: detail, waiver: false };
  }

  const data = (await res.json()) as AgentQueryResponse;
  return { ok: true, data };
}
