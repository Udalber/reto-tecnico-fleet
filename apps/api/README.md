# apps/api — FastAPI lectura operativa + agente

Borde de **lectura** (PRD-40 / SPEC-40-01…04). React habla solo con esta API.

Lee **Cassandra HOT** (`fleet_hot.bus_latest_position`). **No** escribe telemetría (eso es Go ingest). **No** lee Postgres para el mapa ni para el agente.

## Endpoints

| Método | Path | Contrato / notas |
|--------|------|------------------|
| `GET` | `/healthz` | liveness |
| `GET` | `/readyz` | 200 si Cassandra reachable; 503 si no |
| `GET` | `/v1/buses` | `buses.list.v1` |
| `GET` | `/v1/buses/{bus_id}` | `buses.position.v1` o 404 |
| `GET` | `/v1/stream/positions` | SSE `text/event-stream` |
| `POST` | `/v1/agent/query` | LangChain/Gemini + tools HOT (`{"question"}` → `{"answer", "tool_traces?"}`) |

No existe `POST /telemetry` en esta API.

### Agente NL (SPEC-40-03)

- Provider MVP: **Gemini** vía `langchain-google-genai` ≥4 (`ChatGoogleGenerativeAI`) + loop de tools manual (preserva `thought_signature` de Gemini 3).
- Modelo/provider por env: `LLM_PROVIDER=gemini`, `LLM_MODEL=gemini-3.5-flash` (ajustable; `gemini-2.0-flash` deprecado en la API Google).
- API key solo por env: `GOOGLE_API_KEY` (alias `GEMINI_API_KEY`). Nunca en repo ni logs.
- Tools (solo lectura Cassandra): `get_bus_state`, `list_stopped_buses`, `list_buses`.
- Shape de estado: `agent.tool.bus_state.v1`.
- Sin writes, sin Kafka, sin Postgres/Metabase en tools.
- Ejecución en `asyncio.to_thread` + `AGENT_TIMEOUT_SEC` (default 90) para no bloquear el SSE.
- Si falta la key: API arranca; `POST /v1/agent/query` responde **503**. Rate limit Gemini → **429**.

Preguntas demo:

1. «¿Qué buses llevan detenidos más de 20 minutos?»
2. «¿Dónde está el BUS-042?» (usar un `bus_id` real de `GET /v1/buses`)
3. Bus inexistente → respuesta honesta, sin inventar coordenadas.

### SSE — política MVP (SPEC-40-02)

- Poll Cassandra cada **`SSE_POLL_INTERVAL_SEC`** (default **3 s**).
- Emite un evento `event: snapshot` cuyo `data` es un JSON `buses.list.v1`.
- Heartbeat comentario SSE (`: heartbeat`) cada **`SSE_HEARTBEAT_SEC`** (default **10 s**, ≤15 s).
- I/O Cassandra en `asyncio.to_thread` (no bloquea el event loop).

## Layout Clean Architecture

```text
app/
  main.py
  api/routers/           # HTTP delgado
  application/           # use cases (buses, agent_query, agent_fleet)
  domain/                # models + ports (sin FastAPI/LangChain/drivers)
  infrastructure/        # config, Cassandra, gemini_agent, agent_tools
```

## Variables de entorno

Ver `.env.example` en la raíz del monorepo:

| Var | Default | Rol |
|-----|---------|-----|
| `CASSANDRA_CONTACT_POINTS` | `127.0.0.1` | hosts (Compose interno: `cassandra`) |
| `CASSANDRA_PORT` | `9042` | CQL |
| `CASSANDRA_KEYSPACE` | `fleet_hot` | keyspace HOT |
| `CASSANDRA_TIMEOUT_SEC` | `5` | connect + query timeout |
| `CORS_ORIGINS` | `http://localhost:5173,...` | orígenes portal |
| `SSE_POLL_INTERVAL_SEC` | `3` | intervalo poll → SSE |
| `SSE_HEARTBEAT_SEC` | `10` | keep-alive SSE |
| `API_READ_TOKEN` | (vacío) | auth lectura opcional |
| `FASTAPI_HOST_PORT` | `8000` | puerto host Compose |
| `LLM_PROVIDER` | `gemini` | provider agente |
| `LLM_MODEL` | `gemini-3.5-flash` | modelo Gemini |
| `GOOGLE_API_KEY` | (vacío) | key Gemini (requerida para el agente) |
| `AGENT_TIMEOUT_SEC` | `90` | timeout query agente |
| `LLM_TEMPERATURE` | `0.2` | temperatura LLM |
| `LANGCHAIN_TRACING_V2` | `false` | LangSmith opcional |

### Seguridad lectura (local demo)

- Sin `POST` de telemetría.
- CORS restringido a `CORS_ORIGINS`.
- Auth lectura opcional (`API_READ_TOKEN`) — **no exigida** en demo local.
- Errores al cliente sin stack trace ni secretos.
- No se loguean streams completos de posiciones ni API keys.

## Correr local (binario)

```powershell
# desde apps/api (Cassandra up)
python -m venv .venv
.\.venv\Scripts\Activate.ps1
pip install -r requirements.txt
$env:CASSANDRA_CONTACT_POINTS = "127.0.0.1"
# $env:GOOGLE_API_KEY = "..."   # desde .env; no pegar en historial compartido
uvicorn app.main:app --host 0.0.0.0 --port 8000 --reload
```

## Compose

```powershell
docker compose -f infra/docker/docker-compose.yml --env-file .env up -d --build api
```

`GOOGLE_API_KEY` / `LLM_*` entran por `env_file` (`.env`) y se reafirman en `environment` del servicio `api`.

## Curl rápido

```powershell
curl.exe -s http://localhost:8000/healthz
curl.exe -s http://localhost:8000/readyz
curl.exe -s http://localhost:8000/v1/buses
curl.exe -s http://localhost:8000/v1/buses/BUS-SMOKE-001

# Agente (Gemini)
curl.exe -s -X POST http://localhost:8000/v1/agent/query `
  -H "Content-Type: application/json" `
  -d "{\"question\":\"¿Qué buses llevan detenidos más de 20 minutos?\"}"

# SSE (Ctrl+C para cortar)
curl.exe -sN -H "Accept: text/event-stream" http://localhost:8000/v1/stream/positions
```

Tras un ping vía go-ingest + workers, el bus debe aparecer en `GET /v1/buses` y ser consultable por el agente.

Smoke E2E del write-path: `scripts/smoke-e2e.ps1` (raíz del repo).
