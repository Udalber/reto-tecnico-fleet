# apps/web — Fleet Portal (React)

Portal de administración: mapa RT, listado/alertas detenidos y chat del agente.  
**Solo habla con FastAPI** (`VITE_API_BASE_URL`). No Kafka, Cassandra, Go ingest ni Metabase.

Specs: `specs/50-web-react/` (SPEC-50-01..04). Skill: `.cursor/skills/crear-front-portal/`.

## Layout

```text
src/
  api/        # fetch REST + EventSource; tipos buses.*.v1
  features/   # map | buses | chat
  shared/     # badge SSE, formatters
  App.tsx
```

## Dev local

```powershell
# Desde repo root: FastAPI arriba (Compose o uvicorn)
Copy-Item apps\web\.env.example apps\web\.env   # si hace falta
cd apps\web
npm install
npm run dev
```

Abrí `http://localhost:5173`. CORS en FastAPI debe incluir ese origen (`CORS_ORIGINS`).

| Capacidad | Endpoint |
|-----------|----------|
| Snapshot | `GET /v1/buses` |
| Stream | `EventSource` → `GET /v1/stream/positions` (`event: snapshot`) |
| Chat | `POST /v1/agent/query` — **501** = waiver LLM (mensaje claro en UI) |

## Build

```powershell
cd apps\web
npm run build
npm run preview
```

## Docker / Compose

Servicio `web` en `infra/docker/docker-compose.yml` (nginx :80 → host `5173`).

```powershell
docker compose -f infra/docker/docker-compose.yml --env-file .env up -d --build web
```

`VITE_API_BASE_URL` se pasa como build-arg (default `http://localhost:8000` para el browser en el host).

## Prohibiciones (ui-clients)

- Sin clientes Kafka/Cassandra/Postgres/Go/Metabase.
- Chat: texto plano; **no** `dangerouslySetInnerHTML` con HTML del LLM.
