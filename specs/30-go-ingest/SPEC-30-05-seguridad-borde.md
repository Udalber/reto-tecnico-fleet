---
id: SPEC-30-05
title: Seguridad básica del borde Go ingest
prd: PRD-30
status: draft
depends_on: [SPEC-30-01, SPEC-10-02]
---

# SPEC-30-05 — Seguridad borde (básica, vale la pena)

## Objetivo

Controles **MVP** en `apps/go-ingest` que justifican el borde Go “por seguridad” sin OAuth/mTLS enterprise.

## Controles obligatorios

### 1. Autenticación

- Todo `POST /v1/telemetry` exige `Authorization: Bearer <token>` **o** `X-API-Key: <token>`.
- Token solo en env (`INGEST_TOKEN`); nunca en repo.
- Fallo → **401** con body genérico (`{"error":"unauthorized"}`); no revelar si el header faltó vs fue incorrecto en mensajes distintos (mismo shape).

### 2. Validación de entrada

- Body debe cumplir `telemetry.event.v1` (campos required + rangos lat/lon).
- Inválido → **400**.
- `Content-Type` debe ser `application/json` (si no → 415 o 400 documentado).

### 3. Límite de tamaño

- Max body **32 KiB** (configurable por env, default 32KiB).
- Exceso → **413** (o 400 con código `payload_too_large`).

### 4. Timeouts

- Read / write / idle timeouts en el HTTP server (ej. read header 5s, read body 10s, write 10s — valores en config).
- Context con timeout en produce a Kafka (ej. 5s).

### 5. Rate limit básico

- Límite por token (o por IP si no hay token aún en middleware order: **auth primero**, luego rate limit).
- Default sugerido: **N req/s** por token (ej. 100/s) con burst pequeño; 429 + `Retry-After` opcional.
- Suficiente para demo; k6 puede usar el mismo token (documentar techo).

### 6. Headers de respuesta mínimos

- `X-Content-Type-Options: nosniff`
- No exponer stack traces ni versiones internas en errores 5xx al cliente.

### 7. Logging y PII

- Logs: `bus_id`, `idem_key`, `source`, status — **no** loguear token.
- `lat`/`lon`: no en nivel info por defecto (debug opcional); alineado a SPEC-10-02.

### 8. TLS

- Local Compose: HTTP OK.
- README: en prod TLS termina en reverse proxy / load balancer; el servicio confía en red interna.

## Controles explícitamente OUT (MVP)

mTLS mutuo, OAuth2/OIDC, WAF, rotación automática de secrets, firma HMAC del body, IP allowlist cloud.

## Aceptación

1. **Given** request sin credenciales, **when** POST, **then** 401 genérico.
2. **Given** body > 32KiB, **when** POST, **then** 413/400 y no produce a Kafka.
3. **Given** JSON inválido, **when** POST, **then** 400 y no produce.
4. **Given** ráfaga sobre el rate limit, **when** continúa, **then** 429 en parte de las requests.
5. **Given** logs de una request OK, **when** se inspeccionan, **then** no aparece el token ni un volcado innecesario de coordenadas en info.
6. **Given** sustentación, **when** se pide “seguridad del borde”, **then** se señalan estos controles en código/config.

## DoD

- [ ] Middleware/auth + limit size + timeouts + rate limit implementados o checklist en scaffold.
- [ ] PRD-30 referencia esta spec.
- [ ] `.env.example` documenta `INGEST_TOKEN` y opcionales (`MAX_BODY_BYTES`, rate limit).

## Relación

Complementa SPEC-30-01 (API). Circuit breaker → SPEC-30-04. Hooks Cursor no sustituyen esto (son del IDE, no del servicio).
