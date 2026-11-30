---
id: SPEC-50-01
title: Mapa en tiempo real (snapshot + SSE)
prd: PRD-50
status: draft
depends_on: [SPEC-40-01, SPEC-40-02, SPEC-10-03]
---

# SPEC-50-01 — Mapa RT

## Objetivo

Mostrar buses vivos en un mapa alimentado **solo** por FastAPI (secuencia DEC-001 §4.2).

## Flujo

1. Al montar: `GET /v1/buses` → pintar markers (`buses.list.v1` / items `buses.position.v1`).
2. Abrir `EventSource` a `GET /v1/stream/positions`.
3. Por cada evento: parsear JSON y actualizar marker por `bus_id` (crear si no existe).
4. UI de estado del stream: `idle` | `connecting` | `live` | `error`.
5. Reconexión: backoff simple (p. ej. 1s → 2s → 5s, cap 15s) o `EventSource` nativo + banner de error.

## UI mapa

- Librería MVP: **Leaflet** + tiles OSM (sin key de pago).
- Marker mínimo: `bus_id` en popup/tooltip; color opcional por `motion_status` (`moving` / `stopped` / `unknown`).
- No overlay clutter (stats strips, chips); un mapa + estado de conexión.

## Prohibiciones (`ui-clients`)

- Polling a Metabase/Postgres/Cassandra.
- Llamar a Go ingest.
- Inventar posiciones si el stream falla (mostrar último snapshot + error).

## Aceptación

1. **Given** FastAPI con N buses HOT, **when** carga el portal, **then** el mapa muestra N markers alineados al snapshot.
2. **Given** SSE activo y un ping nuevo en HOT, **when** llega el evento, **then** el marker se mueve/actualiza en ≤ intervalo documentado del stream + margen UI.
3. **Given** FastAPI caído, **when** SSE falla, **then** UI muestra `error` y reintenta; no deja de mostrar el último estado conocido sin aviso.
4. **Given** código del cliente, **when** se revisa, **then** base URL solo apunta a FastAPI (`VITE_API_BASE_URL` o equivalente).

## DoD

- [ ] Vista mapa en `apps/web` funcional en demo local.
- [ ] Snapshot + SSE + reconexión visibles.
- [ ] Skill `crear-front-portal` puede ejecutarse contra esta spec.

## Fuera de alcance

Clustering avanzado; geofencing visual; WebSocket si SSE basta.
