---
id: SPEC-50-02
title: Listado de buses y alertas básicas
prd: PRD-50
status: draft
depends_on: [SPEC-50-01, SPEC-40-01]
---

# SPEC-50-02 — Listado y alertas

## Objetivo

Panel mínimo demeable junto al mapa: lista de buses y señal de **detenidos** (brief F-C1 alertas).

## Listado

- Fuente: mismo snapshot `GET /v1/buses` (y opcionalmente refresh vía eventos SSE del mapa — compartir store/estado).
- Columnas MVP: `bus_id`, `motion_status`, `speed_kmh`, `updated_at`, `route_id` (si viene).
- Click en fila → centrar mapa en ese bus (si mapa ya montado).

## Alertas básicas

- Regla UI MVP: buses con `motion_status === "stopped"` (y si existe `stopped_since`, opcionalmente > 20 min calculado en cliente **solo para visual**; la verdad operativa del agente sigue en tools FastAPI).
- Lista o badge “Detenidos (N)”; sin design system.
- Empty: “Sin buses detenidos” / “Sin datos” según snapshot vacío vs error.

## Estados

| Estado | UI |
|--------|-----|
| loading | Skeleton o spinner en panel |
| empty | Mensaje claro |
| error | Mensaje + retry manual del snapshot |
| ready | Tabla/lista poblada |

## Aceptación

1. **Given** snapshot con buses stopped y moving, **when** se abre el panel, **then** se distinguen en listado/alerta.
2. **Given** click en `bus_id`, **when** mapa activo, **then** el mapa enfoca ese marker.
3. **Given** `GET /v1/buses` 503, **when** carga, **then** error visible (no tabla inventada).

## DoD

- [ ] Panel listado + alerta detenidos en demo.
- [ ] No lee Metabase ni Postgres.

## Fuera de alcance

CRUD de rutas; edición de geocercas; notificaciones push.
