---
id: SPEC-10-04
title: Modelo Cassandra HOT — última posición por bus_id
prd: PRD-10
status: draft
---

# SPEC-10-04 — Cassandra HOT

## Objetivo

Modelar el store operativo: **última localización por `bus_id`**, motion/detenidos, idempotencia, lecturas para mapa y agente.

## Keyspace

```cql
CREATE KEYSPACE IF NOT EXISTS fleet_hot
WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};
```

(Compose local; RF=1 aceptable en MVP.)

## Tabla principal — estado actual

Partition key = `bus_id` (lookup O(1) para mapa y tools).

```cql
CREATE TABLE IF NOT EXISTS fleet_hot.bus_latest_position (
  bus_id text PRIMARY KEY,
  lat double,
  lon double,
  speed_kmh double,
  heading_deg double,
  ts timestamp,
  updated_at timestamp,
  motion_status text,
  stopped_since timestamp,
  route_id text,
  source text,
  last_idem_key text
);
```

### Reglas de escritura (Worker A)

1. Upsert por `bus_id`.
2. Si `idem_key` == `last_idem_key` → no-op (dedup).
3. Si `speed_kmh` &lt; umbral (ej. 1.0) → `motion_status = stopped`; si pasa a stopped y `stopped_since` es null → set now; si vuelve a moving → `stopped_since = null`.
4. `updated_at` = now del worker; `ts` = timestamp del evento.

## Tabla opcional — serie corta (MVP should)

```cql
CREATE TABLE IF NOT EXISTS fleet_hot.bus_position_history (
  bus_id text,
  ts timestamp,
  lat double,
  lon double,
  speed_kmh double,
  idem_key text,
  PRIMARY KEY (bus_id, ts)
) WITH CLUSTERING ORDER BY (ts DESC)
  AND default_time_to_live = 86400;
```

Usar para “más rápido en la última hora” si no basta el estado actual. Si el timebox aprieta, diferir y documentar en bitácora.

## Lecturas requeridas

| Uso | Acceso |
|-----|--------|
| Mapa / listado | `SELECT` all o por `bus_id` desde `bus_latest_position` |
| Agente un bus | `WHERE bus_id = ?` |
| Detenidos &gt; N min | Leer stopped + filtrar `stopped_since` en app/tool (ok en MVP con flota demo acotada) |

## Aceptación

1. **Given** dos eventos mismo `bus_id` distinta `idem_key`, **when** Worker A procesa, **then** una sola fila latest con el más reciente según `ts`.
2. **Given** mismo `idem_key` dos veces, **when** reprocesa, **then** estado HOT idéntico (idempotente).
3. **Given** bus parado &gt; 20 min (`stopped_since`), **when** tool pregunta detenidos, **then** el bus aparece (cálculo `stopped_minutes`).
4. **Given** FastAPI, **when** arma `buses.position.v1`, **then** puede mapear 1:1 desde esta tabla.

## DoD

- [ ] CQL aplicado en Compose (cuando exista infra).
- [ ] Worker A implementa upsert + dedup + motion.
- [ ] Contrato lectura alineado a SPEC-10-03.

## Fuera de alcance

Materialized views complejas, multi-DC, SASI indexes enterprise.
