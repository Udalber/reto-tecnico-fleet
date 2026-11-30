# Reto técnico — Monitoreo RT de buses

Monorepo local-first (DEC-001): telemetría → Go → Kafka → Cassandra HOT + Postgres/Metabase → FastAPI → React; móvil RN offline-first.

## Demo local

```powershell
Copy-Item .env.example .env
docker compose -f infra/docker/docker-compose.yml --env-file .env up -d --build
docker compose -f infra/docker/docker-compose.yml --env-file .env ps
```

Detalle: [`infra/docker/README.md`](infra/docker/README.md).

### URLs (host)

| Servicio | URL |
|----------|-----|
| Portal React | http://localhost:5173 |
| FastAPI (lectura) | http://localhost:8000 · docs `/docs` |
| Go ingest (escritura) | http://localhost:8080 · `GET /healthz` |
| Metabase (BI ≈ Druid) | http://localhost:3000 |

Servicios Compose: Redpanda (Kafka), Cassandra, Postgres, Metabase, go-ingest, workers A/B, FastAPI (`api`), web.

### Smoke E2E (write-path)

```powershell
.\scripts\smoke-e2e.ps1
```

```bash
bash scripts/smoke-e2e.sh
```

Comprueba `GET /healthz` → `POST /v1/telemetry` (token desde `.env`) → fila en Cassandra + Postgres. Exit 0 = PASS.

```powershell
curl.exe -s http://localhost:8000/v1/buses
```

### Monte Carlo (flota sintética)

```powershell
docker compose -f infra/docker/docker-compose.yml --env-file .env --profile sim up -d montecarlo
```

O binario local: [`apps/montecarlo/README.md`](apps/montecarlo/README.md) (`source=montecarlo` → Go ingest o Kafka lab).

### k6 carga / caos (SPEC-20-04)

Solo contra Go ingest **local** — sin MSK/Druid cloud.

```powershell
# Ver comando completo y umbrales en infra/k6/README.md
$token = (Get-Content .env | Where-Object { $_ -match '^INGEST_TOKEN=' }) -replace '^INGEST_TOKEN=',''
docker run --rm `
  -e INGEST_TOKEN="$token" `
  -e BASE_URL=http://host.docker.internal:8080 `
  -e VUS=3 -e DURATION=30s -e BUSES=50 -e THINK_MS=100 `
  -v "${PWD}/infra/k6:/scripts" `
  grafana/k6 run /scripts/telemetry-chaos.js
```


Skill: `.cursor/skills/correr-k6-local/`. Nota smoke: [`infra/k6/results/SMOKE-NOTE.md`](infra/k6/results/SMOKE-NOTE.md).

### Video / sustentación

Guion breve (arquitectura → demo → 2 min entorno agéntico): skill [`.cursor/skills/entrega-reto/`](.cursor/skills/entrega-reto/SKILL.md) + [DEC-002](.cursor/decisiones/DEC-002-entorno-trabajo-agentico.html) + ciclos en [DEC-006](.cursor/decisiones/DEC-006-ciclos-agentes.html).

Auditoría IA (≥2 casos): [`docs/auditoria-ia/`](docs/auditoria-ia/).

IaC stub (sin $): [`infra/terraform/`](infra/terraform/).

## Mapa rápido

| Path | Rol |
|------|-----|
| `apps/go-ingest` | Escritura telemetría (Go) |
| `apps/workers` | Worker A Cassandra / Worker B Postgres |
| `apps/api` | Lectura REST/SSE (FastAPI); agent 501 sin LLM key / hasta SPEC-40-03 |
| `apps/web` | Portal React |
| `apps/mobile` | RN / Expo offline-first |
| `apps/montecarlo` | Simulador flota (SPEC-20-03) |
| `scripts/` | Smoke E2E |
| `infra/docker` | Compose |
| `infra/k6` | Carga/caos (`telemetry-chaos.js`) |
| `infra/terraform` | Stub IaC (MSK/ECS/RDS outline) |
| `docs/auditoria-ia/` | Casos rechazo/refactor anti-IA |
| `PRD/` · `specs/` | Producto y SDD |
| `.cursor/decisiones/` | DEC + bitácora |

## No negociables

- Escritura = Go; lectura/agente = FastAPI; UI no habla con Kafka/Cassandra/Postgres.
- Sin secrets en git (usar `.env` desde `.env.example`).
- Sin MSK/Druid bajo k6 — Compose local.
