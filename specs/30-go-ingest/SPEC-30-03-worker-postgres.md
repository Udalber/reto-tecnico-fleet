---
id: SPEC-30-03
title: Worker B — Kafka ANALYTICS → Postgres
prd: PRD-30
status: draft
depends_on: [SPEC-10-05, SPEC-20-01, SPEC-20-02]
---

# SPEC-30-03 — Worker B (Postgres)

## Objetivo

Consumir `fleet.telemetry.analytics.v1` e insertar hechos en `telemetry_facts` (SPEC-10-05).

## Loop

1. Consume JSON.
2. Validar campos mínimos.
3. `INSERT` con `ON CONFLICT (idem_key) DO NOTHING` (o equivalente).
4. Commit offset **tras** insert exitoso (incluye conflict = éxito idempotente).
5. No tocar Cassandra.

## Aceptación

1. **Given** evento nuevo, **when** B procesa, **then** fila en `telemetry_facts`.
2. **Given** `idem_key` duplicada, **when** B reprocesa, **then** una sola fila.
3. **Given** Postgres down, **when** write falla, **then** no commit.
4. **Given** Metabase/MCP RO, **when** consultan, **then** ven datos sin necesitar B corriendo en ese instante.

## DoD

- [ ] Binario/cmd `worker-analytics`.
- [ ] DSN por env; migraciones/DDL aplicables desde infra.
- [ ] Sin privilegios de superuser en runtime.

## Fuera de alcance

Agregaciones en el worker (vistas SQL bastan).
