# Reto técnico — Monitoreo RT de buses

Monorepo local-first ([DEC-001](.cursor/decisiones/DEC-001-arquitectura-stack-runtime.html)):  
telemetría → **Go ingest** → **Kafka (Redpanda)** → **Cassandra HOT** + **Postgres/Metabase** → **FastAPI** → **React**; móvil **Expo/RN** offline-first.

Repo: https://github.com/Udalber/reto-tecnico-fleet

## Prerrequisitos (máquina local)

| Herramienta | Para qué | Notas |
|-------------|----------|--------|
| **Docker Desktop** (+ WSL2 en Windows) | Levantar todo el stack | Motor corriendo antes de `compose up` |
| **Git** | Clonar | — |
| **Go 1.22+** (opcional) | Monte Carlo / go-ingest fuera de Docker | Solo si corrés binarios en host |
| **Node 20+** (opcional) | `apps/web` o `apps/mobile` en host | Compose ya trae web buildado |
| **Python 3.11+** (opcional) | API en host | Compose trae `api` |
| **curl** / PowerShell | Smoke y healthchecks | — |
| **GOOGLE_API_KEY** (Gemini) | Chat LangChain en el portal | Pegar en `.env`; sin key el agente no responde |

No hace falta instalar Kafka, Cassandra ni Postgres en el host: van en Compose.

## Demo local (camino feliz)

```powershell
git clone https://github.com/Udalber/reto-tecnico-fleet.git
cd reto-tecnico-fleet
Copy-Item .env.example .env
# Editar .env: INGEST_TOKEN (≥32 chars) y GOOGLE_API_KEY para el agente

docker compose -f infra/docker/docker-compose.yml --env-file .env up -d --build
docker compose -f infra/docker/docker-compose.yml --env-file .env ps
```

Detalle Compose: [`infra/docker/README.md`](infra/docker/README.md).

Metabase (admin + 3 KPIs), una vez healthy:

```powershell
.\scripts\metabase-setup.ps1
```

Login Metabase: vars `METABASE_ADMIN_*` de `.env` (defaults demo en `.env.example`).

### URLs (host)

| Servicio | URL |
|----------|-----|
| Portal React (mapa + chat) | http://localhost:5173 |
| FastAPI lectura / agente | http://localhost:8000 · docs `/docs` |
| Go ingest (escritura) | http://localhost:8080 · `GET /healthz` |
| Metabase (BI ≈ Druid) | http://localhost:3000 · dashboard Fleet BI MVP |

Servicios Compose: Redpanda (Kafka), Cassandra, Postgres, Metabase, go-ingest, worker Cassandra, worker Postgres, FastAPI (`api`), web.

### Smoke E2E (write-path)

```powershell
.\scripts\smoke-e2e.ps1
```

```bash
bash scripts/smoke-e2e.sh
```

Comprueba health → `POST /v1/telemetry` → fila en Cassandra + Postgres. Exit 0 = PASS.

```powershell
curl.exe -s http://localhost:8000/v1/buses
```

### Monte Carlo (flota sintética)

Flota sintética vía Go ingest o profile Compose: [`apps/montecarlo/README.md`](apps/montecarlo/README.md).

Peek Kafka HOT:

```powershell
docker exec fleet-kafka rpk topic consume fleet.telemetry.hot.v1 -n 10 -o end -f '%k %v\n'
```

### k6 carga / caos (SPEC-20-04)

Solo contra Go ingest **local** — sin MSK/Druid cloud. Ver [`infra/k6/README.md`](infra/k6/README.md).

### Móvil (Expo)

Ver [`apps/mobile/README.md`](apps/mobile/README.md). En demo, Monte Carlo cubre la telemetría sin emulador.

### Video / sustentación

**Video (YouTube no listado):** https://youtu.be/m0FRAjXivRI  

Hoja de entregables §7: [`docs/ENTREGABLES.html`](docs/ENTREGABLES.html).  
Arquitectura + entorno agéntico: [DEC-002](.cursor/decisiones/DEC-002-entorno-trabajo-agentico.html), ciclos [DEC-006](.cursor/decisiones/DEC-006-ciclos-agentes.html).

IaC stub (sin $): [`infra/terraform/`](infra/terraform/).

### Auditoría de IA (fundamental)

Al menos dos rechazos de enfoques del IDE agéntico (detalle en [`docs/auditoria-ia/`](docs/auditoria-ia/) y [`docs/ENTREGABLES.html`](docs/ENTREGABLES.html)):

1. **Un PRD + Go al centro** → se forzó **multi-PRD** y, en una segunda iteración, el **PRD de datos como foco** del desarrollo (no el servicio Go). Ver [003](docs/auditoria-ia/003-un-prd-vs-multi-prd-datos-primero.md).
2. **Un topic + FastAPI en la ingesta** → se forzó **dos topics** (HOT + ANALYTICS), **ingesta solo en Go**, FastAPI como borde de lectura/agente hacia Cassandra, y alimentación con **Monte Carlo**. Ver [004](docs/auditoria-ia/004-un-topic-fastapi-vs-dos-topics-go.md).

Casos técnicos extra (lat/lon pointers, kafka-init rpk): [001](docs/auditoria-ia/001-lat-lon-zero-value.md), [002](docs/auditoria-ia/002-kafka-init-if-not-exists.md).

## Mapa de rutas (para explorar / video)

| Qué | Ruta principal | Entrada útil |
|-----|----------------|--------------|
| **Go ingest** (escritura) | `apps/go-ingest/` | `cmd/ingest/main.go` · `internal/httpapi/` |
| **Workers** | `apps/workers/` | `cmd/worker-cassandra/` · `cmd/worker-analytics/` |
| **Kafka / Redpanda** | `infra/docker/docker-compose.yml` (svc `kafka`) | Topics en `.env`: `fleet.telemetry.hot.v1` / `.analytics.v1` |
| **Cassandra HOT** | `infra/docker/init/cassandra/schema.cql` | Store worker: `apps/workers/internal/cassandra/` |
| **Postgres ≈ Druid** | `infra/docker/init/postgres/` | Worker: `apps/workers/internal/postgres/` |
| **Metabase** | Compose svc `metabase` | Setup: `scripts/metabase-setup.ps1` |
| **FastAPI** (lectura + LangChain) | `apps/api/` | `app/main.py` · `app/api/routers/` · `app/infrastructure/gemini_agent.py` |
| **Front React** (no Svelte) | `apps/web/` | `src/App.tsx` · `src/features/map/` · `src/features/chat/` |
| **Móvil Expo/RN** | `apps/mobile/` | `App.tsx` · `src/offline/` · `src/telemetry/` |
| **Monte Carlo** | `apps/montecarlo/` | `cmd/montecarlo/main.go` · `internal/sim/fleet.go` |
| **Smoke / demo scripts** | `scripts/` | `smoke-e2e.ps1` · `metabase-setup.ps1` |
| **k6** | `infra/k6/` | `telemetry-chaos.js` |
| **Terraform stub** | `infra/terraform/` | `main.tf` |
| **PRD / Specs SDD** | `PRD/` · `specs/` | `PRD/00-DESAFIO.md` |
| **Decisiones / bitácora** | `.cursor/decisiones/` | `DEC-001`…`DEC-006` · `BITACORA.html` |
| **Agentes Cursor** | `.cursor/agents/` | `implementer` · `reviewer` · `tester` |
| **Rules / skills** | `.cursor/rules/` · `.cursor/skills/` | `AGENTS.md` (índice) |

## No negociables

- Escritura = Go; lectura/agente = FastAPI; UI **no** habla con Kafka/Cassandra/Postgres.
- Sin secrets en git (`.env` desde `.env.example`; nunca subir API keys).
- Sin MSK/Druid bajo k6 — Compose local.
