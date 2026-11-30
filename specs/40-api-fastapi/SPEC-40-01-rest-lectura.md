---
id: SPEC-40-01
title: REST lectura operativa (buses)
prd: PRD-40
status: draft
depends_on: [SPEC-10-03, SPEC-10-04]
---

# SPEC-40-01 — REST lectura

## Objetivo

Exponer snapshot/listado para el portal React desde Cassandra HOT.

## Endpoints

| Método | Path | Response |
|--------|------|----------|
| `GET` | `/v1/buses` | `buses.list.v1` |
| `GET` | `/v1/buses/{bus_id}` | `buses.position.v1` (404 si no existe) |

Query opcionales MVP: ninguna obligatoria; `?motion_status=stopped` nice-to-have.

## Comportamiento

1. Leer solo Cassandra (`bus_latest_position`).
2. Mapear a contratos SPEC-10-03.
3. **Prohibido** leer Postgres para el mapa.
4. **Prohibido** `POST` telemetría en esta API.

## Aceptación

1. **Given** HOT con N buses, **when** `GET /v1/buses`, **then** body válido `buses.list.v1` con N ítems (o subset documentado).
2. **Given** `bus_id` existente, **when** `GET /v1/buses/{id}`, **then** 200 + `buses.position.v1`.
3. **Given** id inexistente, **when** GET, **then** 404.
4. **Given** Cassandra down, **when** GET, **then** 503 (no 200 vacío silencioso).

## DoD

- [ ] Rutas implementadas en `apps/api`.
- [ ] Validación/tests de shape JSON (opcional automatizado).
