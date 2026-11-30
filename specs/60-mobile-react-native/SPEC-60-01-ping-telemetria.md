---
id: SPEC-60-01
title: Ping de telemetría ~3s → Go Ingest
prd: PRD-60
status: draft
depends_on: [SPEC-30-01, SPEC-10-03]
---

# SPEC-60-01 — Ping telemetría

## Objetivo

Publicar posición del bus hacia la pipeline vía **Go** (brief F-D1). No Kafka directo. No FastAPI.

## Endpoint

| Método | Path | Body |
|--------|------|------|
| `POST` | `{GO_INGEST_BASE_URL}/v1/telemetry` | `telemetry.event.v1` |

Auth: `Authorization: Bearer <INGEST_TOKEN>` o `X-API-Key` (SPEC-30-01). Token desde config/env de build o secure store — **nunca** commitado.

## Payload MVP

| Campo | Valor |
|-------|--------|
| `bus_id` | Configurable en app (demo: input o env `BUS_ID`) |
| `ts` | ISO-8601 UTC del dispositivo al capturar |
| `lat` / `lon` | GPS (Expo Location o equivalente) |
| `idem_key` | Único por ping (UUID o `bus_id`+`ts`+nonce); **required** |
| `source` | `"mobile"` |
| `speed_kmh` / `heading_deg` | Opcionales si el OS los da |
| `route_id` | Opcional |

## Intervalo

- Target: **~3 s** entre intentos de envío en foreground con red.
- Si GPS no está listo: no inventar coords; reintentar o esperar fix.
- Background: best-effort documentado (MVP puede ser foreground-only si se declara en README).

## UI mínima

- Pantalla conductor: estado `idle` / `sending` / `ok` / `queued` / `error`.
- Mostrar último `lat,lon` y hora de último 202.
- Sin mapa corporativo ni chat.

## Aceptación

1. **Given** Go up + token válido + GPS mock/real, **when** app corre 10 s, **then** ≥2 eventos `source=mobile` llegan a Kafka (vía Go) o Go responde 202 repetidamente.
2. **Given** body sin `idem_key`, **when** se intenta (test), **then** no se envía así — el cliente siempre genera `idem_key`.
3. **Given** sin token, **when** POST, **then** 401 y UI `error` (no loop ciego infinito sin backoff).
4. **Given** código, **when** se busca productor Kafka, **then** no existe en `apps/mobile`.

## DoD

- [ ] Expo/RN app envía pings a Go en demo.
- [ ] Contrato v1 respetado; `source=mobile`.

## Fuera de alcance

Batch multipart; gRPC; telemetría a FastAPI.
