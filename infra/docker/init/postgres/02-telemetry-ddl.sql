-- SPEC-10-05 — Postgres BI (≈Druid) — hechos + vistas KPI
-- Corre en docker-entrypoint-initdb.d solo si el volumen postgres_data está vacío.
-- Si el volumen ya tiene datos, re-aplicar con psql (ver infra/docker/README.md).

CREATE TABLE IF NOT EXISTS telemetry_facts (
  id              BIGSERIAL PRIMARY KEY,
  bus_id          TEXT NOT NULL,
  ts              TIMESTAMPTZ NOT NULL,
  lat             DOUBLE PRECISION NOT NULL,
  lon             DOUBLE PRECISION NOT NULL,
  speed_kmh       DOUBLE PRECISION,
  heading_deg     DOUBLE PRECISION,
  source          TEXT NOT NULL,
  route_id        TEXT,
  idem_key        TEXT NOT NULL,
  ingested_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (idem_key)
);

CREATE INDEX IF NOT EXISTS idx_telemetry_facts_bus_ts
  ON telemetry_facts (bus_id, ts DESC);

CREATE INDEX IF NOT EXISTS idx_telemetry_facts_ts
  ON telemetry_facts (ts DESC);

-- KPI 1: buses con última actividad hace más de 15 minutos
CREATE OR REPLACE VIEW kpi_buses_inactive_15m AS
SELECT bus_id, MAX(ts) AS last_ts
FROM telemetry_facts
GROUP BY bus_id
HAVING MAX(ts) < NOW() - INTERVAL '15 minutes';

-- KPI 2: velocidad promedio por hora
CREATE OR REPLACE VIEW kpi_avg_speed_by_hour AS
SELECT date_trunc('hour', ts) AS hour_bucket,
       AVG(speed_kmh) FILTER (WHERE speed_kmh IS NOT NULL) AS avg_speed_kmh,
       COUNT(*) AS ping_count
FROM telemetry_facts
GROUP BY 1
ORDER BY 1 DESC;

-- KPI 3: volumen por source (mobile / montecarlo / k6)
CREATE OR REPLACE VIEW kpi_pings_by_source AS
SELECT source, COUNT(*) AS ping_count, COUNT(DISTINCT bus_id) AS buses
FROM telemetry_facts
GROUP BY source;

-- Ampliar grants SELECT para fleet_ro (MCP / Metabase RO) sobre tablas y vistas nuevas
GRANT SELECT ON ALL TABLES IN SCHEMA public TO fleet_ro;
GRANT SELECT ON ALL SEQUENCES IN SCHEMA public TO fleet_ro;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO fleet_ro;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON SEQUENCES TO fleet_ro;
