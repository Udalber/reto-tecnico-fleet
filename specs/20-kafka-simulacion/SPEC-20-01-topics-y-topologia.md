---
id: SPEC-20-01
title: Topics Kafka y topología demo
prd: PRD-20
status: draft
---

# SPEC-20-01 — Topics y topología

## Objetivo

Fijar nombres, particiones, retención y roles produce/consume para el MVP local (Compose).

## Topics

| Nombre | Partitions (demo) | Retención sugerida | Productor | Consumidor |
|--------|-------------------|--------------------|-----------|------------|
| `fleet.telemetry.hot.v1` | 3 | 24h (local) | Go ingest (y lab Monte Carlo B) | Worker A |
| `fleet.telemetry.analytics.v1` | 3 | 24h (local) | Go ingest (y lab Monte Carlo B) | Worker B |

## Reglas

1. **Partition key** = `bus_id` (string del JSON). Garantiza orden relativo por bus en la partición.
2. **Value** = JSON UTF-8 validable con `telemetry.event.v1`.
3. **Key** Kafka = `bus_id` (bytes/string); alineada al partition key.
4. No crear un tercer topic “combined” en MVP.
5. Broker = Kafka (o Redpanda compatible API) en Compose; **no** MSK para k6.

## Aceptación

1. **Given** Compose up, **when** se listan topics, **then** existen ambos nombres exactos.
2. **Given** un produce con key `BUS-042`, **when** se inspecciona, **then** cae siempre en la misma partición para ese bus.
3. **Given** documentación infra, **when** se lee, **then** RF/particiones del demo están documentados.

## DoD

- [ ] Topics creados por Compose o script idempotente `scripts/` / `infra/docker`.
- [ ] PRD-30/workers referencian estos nombres (no hardcode distintos).

## Fuera de alcance

MirrorMaker, multi-cluster, Schema Registry.
