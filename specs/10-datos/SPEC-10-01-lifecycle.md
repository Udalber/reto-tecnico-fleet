---
id: SPEC-10-01
title: Ciclo de vida del dato de telemetría
prd: PRD-10
status: draft
---

# SPEC-10-01 — Lifecycle

## Objetivo

Definir estados del dato de ubicación de buses y las reglas de transición, incluyendo los dos nacimientos de prueba (Monte Carlo → Go y Monte Carlo → Kafka).

## Estados

| Estado | Significado |
|--------|-------------|
| `born` | Evento creado en origen (móvil, Monte Carlo, k6) |
| `in_transit` | En Kafka (tras produce desde Go, o produce directo documentado) |
| `validated` | Worker aceptó schema + reglas básicas |
| `hot` | Persistido en Cassandra; visible a FastAPI / LangChain / mapa |
| `analytics` | Persistido en Postgres; visible a Metabase |
| `expired` | Fuera de retención / TTL |

## Nacimientos válidos

| ID | Camino | Notas |
|----|--------|-------|
| A | Origen → **Go ingest** → Kafka (ambos topics) | Camino prod y demo preferida (Monte Carlo simula celulares) |
| B | Monte Carlo / lab → **Kafka directo** (mismo JSON) | Solo pruebas; documentar en script; no sustituye A en demo de borde |

## Reglas (aceptación)

1. **Given** un evento en `born` por camino A, **when** Go valida y produce, **then** el evento está `in_transit` en HOT y ANALYTICS (o fallo parcial documentado).
2. **Given** un evento `in_transit`, **when** Worker A valida, **then** pasa a `hot` con última posición por `bus_id` actualizada.
3. **Given** el mismo evento (o copia) en topic ANALYTICS, **when** Worker B valida, **then** existe fila/hecho en Postgres (`analytics`).
4. **Given** duplicados con misma `idem_key`, **when** se reprocesan, **then** no hay doble verdad en `hot` (una fila de estado por `bus_id`).
5. **Given** un evento inválido (schema roto), **when** worker lo ve, **then** no escribe `hot`/`analytics`; se registra métrica/log (no silencio).
6. **Given** FastAPI o LangChain, **when** consultan buses, **then** solo leen `hot` (nunca inventan `bus_id`).
7. **Given** Metabase, **when** consulta BI, **then** solo lee `analytics` (Postgres), no Cassandra como mapa RT.

## DoD

- [ ] Este documento revisado y referenciado desde PRD-10.
- [ ] Caminos A/B explícitos en scripts futuros de Monte Carlo.
- [ ] Ninguna spec de implementación contradice estas reglas.

## Fuera de alcance

Implementación de workers (PRD-30), nombres de topics (PRD-20).
