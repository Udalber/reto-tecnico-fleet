---
id: SPEC-10-05
title: Postgres analítico (≈Druid) + KPIs Metabase
prd: PRD-10
status: draft
---

# SPEC-10-05 — Postgres BI

## Objetivo

Sink analítico alimentado por Worker B: hechos + rol solo lectura + KPIs mínimos en Metabase.

## Base y rol

- DB: `fleet_analytics`
- App writer (Worker B): rol con INSERT
- MCP / Metabase lectura: rol `fleet_ro` **SELECT only** (alineado a `.env.example` / mcp.json)

## DDL — hechos

```sql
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
```

Dedup analytics: `UNIQUE (idem_key)` — el 10% dup de k6 no infla hechos.

## Vistas KPI (MVP)

```sql
-- Buses con última actividad hace más de 15 minutos (inactivos recientes)
CREATE OR REPLACE VIEW kpi_buses_inactive_15m AS
SELECT bus_id, MAX(ts) AS last_ts
FROM telemetry_facts
GROUP BY bus_id
HAVING MAX(ts) < NOW() - INTERVAL '15 minutes';

-- Velocidad promedio por hora (última ventana)
CREATE OR REPLACE VIEW kpi_avg_speed_by_hour AS
SELECT date_trunc('hour', ts) AS hour_bucket,
       AVG(speed_kmh) FILTER (WHERE speed_kmh IS NOT NULL) AS avg_speed_kmh,
       COUNT(*) AS ping_count
FROM telemetry_facts
GROUP BY 1
ORDER BY 1 DESC;

-- Volumen por source (mobile / montecarlo / k6)
CREATE OR REPLACE VIEW kpi_pings_by_source AS
SELECT source, COUNT(*) AS ping_count, COUNT(DISTINCT bus_id) AS buses
FROM telemetry_facts
GROUP BY source;
```

## Metabase (aceptación demo)

1. Pregunta/dashboard: **pings por source**.
2. Pregunta/dashboard: **avg speed by hour** (o tabla).
3. Pregunta/dashboard: **buses inactivos > 15 min**.

No usar Metabase como mapa RT.

## Aceptación

1. **Given** Worker B inserta evento válido, **when** query `telemetry_facts`, **then** existe fila con mismo `idem_key`.
2. **Given** duplicado misma `idem_key`, **when** reinserta, **then** no hay segunda fila (unique).
3. **Given** Metabase con user RO, **when** corre las 3 KPIs, **then** hay resultado sin error de permisos.
4. **Given** MCP postgres, **when** conecta como RO, **then** puede SELECT; no INSERT.

## DoD

- [ ] DDL en repo (`infra/` o migrations) cuando exista scaffold.
- [ ] Tres KPIs visibles o documentados en Metabase.
- [ ] Rol `fleet_ro` creado en Compose.

## Fuera de alcance

Druid, rollups materializados complejos, particionado mensual automático.
