---
id: SPEC-30-02
title: Worker A — Kafka HOT → Cassandra
prd: PRD-30
status: draft
depends_on: [SPEC-10-04, SPEC-20-01, SPEC-20-02]
---

# SPEC-30-02 — Worker A (Cassandra)

## Objetivo

Consumir `fleet.telemetry.hot.v1` y materializar HOT según SPEC-10-04.

## Loop

1. Consume mensaje (JSON).
2. Validar schema / campos mínimos.
3. Si inválido → log + skip commit según política (MVP: commit tras skip métrica para no bloquear partición; o DLQ — documentar elección: **skip+métrica+commit**).
4. Si `idem_key == last_idem_key` en fila actual → no-op + commit.
5. Upsert `bus_latest_position` (lat, lon, speed, ts, motion_status, stopped_since, source, route_id, last_idem_key, updated_at).
6. Opcional: insert history con TTL.
7. **Commit offset solo tras** upsert OK.

## Motion (resumen)

- `speed_kmh < 1.0` (configurable) → `stopped`; set `stopped_since` si null.
- else → `moving`; `stopped_since = null`.
- null speed → `unknown` (no pisar stopped_since agresivamente; documentar: MVP set unknown y clear stopped_since).

## Aceptación

1. **Given** evento válido nuevo, **when** A procesa, **then** fila latest existe/actualizada.
2. **Given** mismo `idem_key` dos veces, **when** A procesa, **then** estado idéntico.
3. **Given** Cassandra timeout, **when** A falla write, **then** **no** hace commit (reintento).
4. **Given** bus parado sostenido, **when** tools leen HOT, **then** `stopped_since` usable para >20 min.

## DoD

- [ ] Binario/cmd `worker-cassandra` (o equivalente).
- [ ] Config: brokers, keyspace, umbral speed.
- [ ] Alineado a `go-writepath` rule.

## Fuera de alcance

Compactación custom; rebuild full history.
