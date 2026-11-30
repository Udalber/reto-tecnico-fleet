---
id: PRD-20
title: Kafka (2 topics), simulación Monte Carlo y caos
status: draft
owner: humano
specs_dir: specs/20-kafka-simulacion
depends_on: [PRD-00, PRD-10]
---

# PRD-20 — Kafka + simulación

Pipeline de **transporte y carga**. El shape del mensaje es `telemetry.event.v1` (SPEC-10-03); aquí se fija topología Kafka, produce/consumo, Monte Carlo y k6.

## Topics (nombres cerrados)

| Topic | Consumidor | Rol |
|-------|------------|-----|
| `fleet.telemetry.hot.v1` | Worker A | Camino HOT → Cassandra |
| `fleet.telemetry.analytics.v1` | Worker B | Camino analytics → Postgres |

- **Partition key:** `bus_id` (orden por bus).
- **Payload:** JSON conforme a `specs/10-datos/contracts/telemetry.event.v1.schema.json`.
- **Produce:** Go ingest hace **doble produce** a ambos topics (detalle de código en PRD-30).

## Monte Carlo

| Modo | Camino | Uso |
|------|--------|-----|
| **A** (preferido) | Monte Carlo → **Go ingest** → Kafka | Simula muchos celulares; ejercita borde de seguridad |
| **B** (lab) | Monte Carlo → **Kafka directo** | Atajo; mismo contrato; no sustituye A en demo de borde |

## k6 / caos

- Target: **Go ingest** (local), nunca MSK cloud.
- Cientos de buses; **~10%** peticiones duplicadas (`idem_key` repetida); **~5%** errores.
- Validar idempotencia HOT + unique analytics (SPEC-10-04/05).

## Scope OUT

Schema Registry / Avro corporativo; MSK bajo carga; un solo topic para ambos caminos; modelo CQL/DDL (PRD-10).

## Specs hijas

| Spec | Archivo |
|------|---------|
| Topics y topología | `SPEC-20-01-topics-y-topologia` |
| Produce y consumo | `SPEC-20-02-produce-y-consumo` |
| Monte Carlo | `SPEC-20-03-montecarlo` |
| k6 caos | `SPEC-20-04-k6-caos` |
