# infra/docker — Compose local-first

Stack de demo (DEC-001): **Redpanda (Kafka-compatible)**, Cassandra, Postgres, Metabase,
go-ingest, workers A/B, FastAPI lectura (`api`). Sin MSK, sin Druid.
Schemas de datos (T-009 / SPEC-10-04/05) viven en `init/`.

## Prerrequisitos

1. Docker Desktop (o engine + Compose v2).
2. Copiar env en la raíz del repo:

```powershell
Copy-Item .env.example .env
```

```bash
cp .env.example .env
```

## Comandos

Desde la **raíz del monorepo**:

```powershell
# Validar YAML + interpolación
docker compose -f infra/docker/docker-compose.yml --env-file .env config

# Levantar infra
docker compose -f infra/docker/docker-compose.yml --env-file .env up -d

# Estado / health
docker compose -f infra/docker/docker-compose.yml --env-file .env ps

# Logs (todos o un servicio)
docker compose -f infra/docker/docker-compose.yml --env-file .env logs -f
docker compose -f infra/docker/docker-compose.yml --env-file .env logs -f kafka postgres

# Bajar
docker compose -f infra/docker/docker-compose.yml --env-file .env down

# Bajar + borrar volúmenes (destructivo para datos locales)
docker compose -f infra/docker/docker-compose.yml --env-file .env down -v
```

## Puertos (host)

| Servicio   | Puerto | Notas |
|------------|--------|--------|
| Kafka API  | `9092` | `KAFKA_BROKERS=localhost:9092` |
| Cassandra  | `9042` | Keyspace `fleet_hot` (SPEC-10-04) |
| Postgres   | `5432` | DB `fleet_analytics`, user `fleet` |
| Metabase   | `3000` | UI; conectar a `postgres:5432` desde Compose |
| Go ingest  | `8080` | `POST /v1/telemetry`, `GET /healthz` |
| FastAPI    | `8000` | `GET /v1/buses`, SSE `/v1/stream/positions` (`FASTAPI_HOST_PORT`) |
| Web portal | `5173` | React+nginx (`WEB_HOST_PORT` → container :80); solo habla con FastAPI |

Dentro de la red `fleet`, el broker se llama **`kafka:9092`** (listener interno).

## Topics (SPEC-20-01)

El servicio one-shot `kafka-init` crea (si no existen), 3 particiones / RF 1:

- `fleet.telemetry.hot.v1` (o `KAFKA_TOPIC_HOT`)
- `fleet.telemetry.analytics.v1` (o `KAFKA_TOPIC_ANALYTICS`)

Recrear / verificar:

```powershell
docker compose -f infra/docker/docker-compose.yml --env-file .env up kafka-init
docker exec fleet-kafka rpk topic list -X brokers=localhost:9092
```

## Schemas de datos (T-009)

### Cassandra HOT (`init/cassandra/schema.cql`)

Keyspace `fleet_hot` + tablas:

- `bus_latest_position` — última posición por `bus_id`
- `bus_position_history` — serie corta con TTL 86400

La imagen oficial de Cassandra **no** ejecuta scripts de init al montar un volumen (a diferencia de Postgres). El servicio one-shot **`cassandra-init`** espera `cassandra` healthy y corre `cqlsh -f /schema/schema.cql`.

Re-aplicar (idempotente con `IF NOT EXISTS`):

```powershell
# Via compose job
docker compose -f infra/docker/docker-compose.yml --env-file .env up cassandra-init

# O directo contra el contenedor ya up
docker exec -i fleet-cassandra cqlsh -f - < infra/docker/init/cassandra/schema.cql
```

Verificar:

```powershell
docker exec fleet-cassandra cqlsh -e "DESCRIBE KEYSPACE fleet_hot"
docker exec fleet-cassandra cqlsh -e "DESCRIBE TABLE fleet_hot.bus_latest_position"
```

### Postgres BI (`init/postgres/`)

| Archivo | Contenido |
|---------|-----------|
| `01-fleet-ro.sql` | Rol `fleet_ro` LOGIN + CONNECT/USAGE + DEFAULT PRIVILEGES SELECT |
| `02-telemetry-ddl.sql` | `telemetry_facts` + índices + 3 vistas KPI + GRANT SELECT a `fleet_ro` |

Los scripts de `init/postgres/` se montan en `docker-entrypoint-initdb.d` y **solo corren en el primer arranque** (volumen `postgres_data` vacío). Si el volumen ya tiene datos, hay que aplicar a mano:

```powershell
# Re-aplicar DDL + grants (idempotente)
Get-Content infra/docker/init/postgres/02-telemetry-ddl.sql -Raw |
  docker exec -i fleet-postgres psql -U fleet -d fleet_analytics
```

```bash
docker exec -i fleet-postgres psql -U fleet -d fleet_analytics < infra/docker/init/postgres/02-telemetry-ddl.sql
```

Verificar:

```powershell
docker exec fleet-postgres psql -U fleet -d fleet_analytics -c "\dt"
docker exec fleet-postgres psql -U fleet -d fleet_analytics -c "\dv"
docker exec fleet-postgres psql -U fleet -d fleet_analytics -c "\dp telemetry_facts"
```

### Vistas KPI (Metabase — SPEC-10-05 / T-017)

1. **`kpi_buses_inactive_15m`** — buses cuya última telemetría es &gt; 15 min.
2. **`kpi_avg_speed_by_hour`** — avg `speed_kmh` por bucket horario + `ping_count`.
3. **`kpi_pings_by_source`** — volumen por `source` (mobile / montecarlo / k6) y buses distintos.

Verificar datos (sin secretos):

```powershell
docker exec fleet-postgres psql -U fleet -d fleet_analytics -c "SELECT * FROM kpi_pings_by_source;"
docker exec fleet-postgres psql -U fleet -d fleet_analytics -c "SELECT * FROM kpi_avg_speed_by_hour LIMIT 10;"
docker exec fleet-postgres psql -U fleet -d fleet_analytics -c "SELECT * FROM kpi_buses_inactive_15m LIMIT 10;"
```

#### Setup automático (recomendado)

Tras Compose healthy (`fleet-metabase` + `fleet-postgres`), desde la raíz del monorepo:

```powershell
.\scripts\metabase-setup.ps1
```

El script:

1. Comprueba `/api/health`.
2. Verifica las 3 vistas KPI vía `psql`.
3. Si es primer arranque (`has-user-setup=false`): `POST /api/setup` con token de `/api/session/properties` y credenciales `METABASE_ADMIN_*` de `.env`.
4. Si ya hay admin: login por API.
5. Añade DB Postgres (`host=postgres`, DB `fleet_analytics`, user `fleet_ro` desde `FLEET_PG_READONLY_URL` / defaults del init).
6. Crea 3 preguntas nativas + dashboard **Fleet BI MVP**.

URLs típicas:

| Qué | URL |
|-----|-----|
| UI | http://localhost:3000 |
| Dashboard | http://localhost:3000/dashboard/&lt;id&gt;-fleet-bi-mvp (el script imprime el id) |
| Colección root | http://localhost:3000/collection/root |

Variables en `.env.example`: `METABASE_URL`, `METABASE_ADMIN_EMAIL`, `METABASE_ADMIN_PASSWORD`, etc. **No** usar Metabase como mapa RT (eso es React → FastAPI).

#### Click-path manual (si el wizard UI bloquea el API)

1. Abrir http://localhost:3000 → crear admin (email/password; guardar los mismos valores en `.env` como `METABASE_ADMIN_*`).
2. **Add your data** → PostgreSQL:
   - Host: `postgres` (nombre del servicio Compose; desde el host sería `localhost`)
   - Port: `5432`
   - Database name: `fleet_analytics`
   - Username: `fleet_ro` (solo lectura) o `fleet`
   - Password: el del rol (init demo: ver `init/postgres/01-fleet-ro.sql` / `FLEET_PG_READONLY_URL`)
3. **New → SQL query** (o Native query) sobre cada vista:
   - `SELECT source, ping_count, buses FROM kpi_pings_by_source;`
   - `SELECT hour_bucket, avg_speed_kmh, ping_count FROM kpi_avg_speed_by_hour ORDER BY 1 DESC;`
   - `SELECT bus_id, last_ts FROM kpi_buses_inactive_15m ORDER BY last_ts;`
4. Guardar cada pregunta → **New → Dashboard** → nombre `Fleet BI MVP` → añadir las 3.
5. Después del admin UI, se puede re-ejecutar `.\scripts\metabase-setup.ps1` (idempotente: reutiliza DB/preguntas/dashboard por nombre).

## Apps

- **go-ingest** — borde HTTP de escritura (SPEC-30-01). Broker interno: `kafka:9092`.
- **worker-cassandra** / **worker-analytics** — Workers A/B (SPEC-30-02/03).
- **api** — FastAPI lectura REST/SSE (SPEC-40-01/02/04). Cassandra interno: `cassandra:9042`. Agent LangChain diferido (501).
- **web** — placeholder (Dockerfile pendiente).

## Smoke E2E

Desde la raíz del monorepo (stack healthy):

```powershell
.\scripts\smoke-e2e.ps1
```

```bash
bash scripts/smoke-e2e.sh
```

Flujo: health go-ingest → POST telemetry (lee `INGEST_TOKEN` de `.env` sin imprimirlo) → espera workers → verifica fila Cassandra (`bus_latest_position`) + Postgres (`telemetry_facts`). Exit 0 = PASS.

Lectura tras un ping:

```powershell
curl.exe -s http://localhost:8000/readyz
curl.exe -s http://localhost:8000/v1/buses
```

Detalle API: [`apps/api/README.md`](../../apps/api/README.md).
