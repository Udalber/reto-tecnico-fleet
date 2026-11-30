---
id: SPEC-30-01
title: Go Ingest HTTP API
prd: PRD-30
status: draft
depends_on: [SPEC-10-03, SPEC-20-01, SPEC-20-02]
---

# SPEC-30-01 — Ingest API

## Objetivo

Exponer el borde HTTP que reciben móvil, Monte Carlo (modo A) y k6.

## Endpoint

| Método | Path | Body |
|--------|------|------|
| `POST` | `/v1/telemetry` | JSON = `telemetry.event.v1` (o wrapper documentado 1:1) |

### Auth MVP

- Header: `Authorization: Bearer <INGEST_TOKEN>` **o** `X-API-Key: <INGEST_TOKEN>`.
- Token solo desde env (`INGEST_TOKEN`); 401 si falta/inválido.
- Detalle ampliado (body limit, rate limit, PII, timeouts): **SPEC-30-05**.
- No mTLS en MVP.

### Respuestas

| Código | Cuándo |
|--------|--------|
| `202 Accepted` | Evento válido y **ambos** produces Kafka OK |
| `400` | JSON/schema inválido |
| `401` | Auth fallida |
| `503` / `502` | Kafka no disponible o fallo de fan-out (SPEC-20-02) |
| `429` | Opcional rate-limit (nice) |

Body de error: JSON simple `{ "error": "...", "code": "..." }` (sin stack traces al cliente).

## Comportamiento

1. Parse + validar contra contrato v1 (campos required).
2. Si `idem_key` ausente → 400 (no inventar en silencio; o generar solo si spec HTTP lo permite — **MVP: required en body**).
3. Produce key=`bus_id` a ambos topics; mismo payload.
4. **Prohibido** hablar con Cassandra/Postgres.
5. Logs estructurados: `bus_id`, `idem_key`, `source` (sin dumps masivos de lat/lon en info).

## Aceptación

1. **Given** body válido + token, **when** Kafka up, **then** 202 y mensaje en ambos topics.
2. **Given** body sin `bus_id`, **when** POST, **then** 400.
3. **Given** sin token, **when** POST, **then** 401.
4. **Given** Kafka down, **when** POST, **then** no 202.
5. **Given** k6/Monte Carlo A, **when** usan este path, **then** funciona sin cambios de contrato.

## DoD

- [ ] Servicio en `apps/go-ingest` con este path.
- [ ] `.env.example` documenta `INGEST_TOKEN` y addr.
- [ ] OpenAPI mínimo opcional; contrato JSON es la fuente de verdad del body.

## Fuera de alcance

Batch upload multipart; gRPC.
