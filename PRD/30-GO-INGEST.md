---
id: PRD-30
title: Go Ingest Gateway + workers de escritura
status: draft
owner: humano
specs_dir: specs/30-go-ingest
depends_on: [PRD-00, PRD-10, PRD-20]
---

# PRD-30 — Go (escritura)

Borde de **seguridad y concurrencia** (goroutines): HTTP ingest + workers que materializan HOT y analytics.  
Semántica de bus: SPEC-20-02. Modelos: SPEC-10-04 / 10-05. Contrato: `telemetry.event.v1`.

## Componentes

| App | Rol |
|-----|-----|
| `apps/go-ingest` | API POST telemetría → validar → doble produce Kafka |
| `apps/workers` (o cmds) | Worker A: hot → Cassandra; Worker B: analytics → Postgres |

## Scope IN

- `POST /v1/telemetry` (nombre exacto en spec): auth mínima, validación JSON Schema / campos, `idem_key`.
- Doble produce a `fleet.telemetry.hot.v1` + `fleet.telemetry.analytics.v1`.
- Worker A: upsert `bus_latest_position` + dedup + motion (SPEC-10-04).
- Worker B: insert hechos + unique `idem_key` (SPEC-10-05).
- Health/readiness; circuit breaker (o timeout+fail-fast) hacia Kafka/Cassandra/Postgres en demo.
- Layout `cmd/` + `internal/` (domain sin drivers).
- **Seguridad básica del borde** (SPEC-30-05): token, body limit, timeouts, rate limit, headers, PII en logs.

## Scope OUT

- Lectura mapa / SSE / LangChain (PRD-40).
- Metabase UI.
- mTLS enterprise; OAuth2/OIDC completo; WAF; HMAC body.

## Specs hijas

| Spec | Contenido |
|------|-----------|
| `SPEC-30-01-ingest-api` | HTTP, auth, códigos, validación |
| `SPEC-30-02-worker-cassandra` | Worker A |
| `SPEC-30-03-worker-postgres` | Worker B |
| `SPEC-30-04-resilience-y-layout` | CB/timeouts, health, estructura repo |
| `SPEC-30-05-seguridad-borde` | Controles MVP de seguridad del ingest |
