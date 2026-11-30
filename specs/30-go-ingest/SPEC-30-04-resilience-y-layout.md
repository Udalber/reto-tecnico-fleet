---
id: SPEC-30-04
title: Resilience, health y layout Go
prd: PRD-30
status: draft
depends_on: [SPEC-30-01, SPEC-30-02, SPEC-30-03]
---

# SPEC-30-04 — Resilience y layout

## Objetivo

Dejar visible el criterio senior de resiliencia (brief: circuit breaker) y una estructura de repo limpia.

## Layout

```text
apps/go-ingest/
  cmd/ingest/main.go
  internal/...
apps/workers/
  cmd/worker-cassandra/main.go
  cmd/worker-analytics/main.go
  internal/...   # o shared module
```

- `internal/domain` sin imports Kafka/gocql/pgx.
- Adapters: kafka, cassandra, postgres, http.

## Health

| Endpoint | Servicio | Señala |
|----------|----------|--------|
| `GET /healthz` | ingest | proceso vivo |
| `GET /readyz` | ingest | Kafka reachable (check liviano) |

Workers: log ready al conectar consumer; exit non-zero si config inválida.

## Circuit breaker / fail-fast (MVP)

Demostrar **al menos un** hop protegido:

| Opción aceptable | Dónde |
|------------------|-------|
| CB hacia Kafka produce (abrir tras N fallos, fail 503) | ingest |
| CB / timeout duro hacia Cassandra en Worker A | worker A |
| CB / timeout hacia Postgres en Worker B | worker B |

Documentar en README cuál se eligió y umbrales (ej. 5 fallos / 30s open).

Timeouts en todos los I/O de red (`context.Context`).

## Aceptación

1. **Given** layout, **when** se revisa, **then** domain no importa drivers.
2. **Given** `/healthz`, **when** GET, **then** 200 si proceso up.
3. **Given** dependencia caída cubierta por CB, **when** se satura, **then** falla rápido (503/error) sin goroutine leak obvia.
4. **Given** brief circuit breaker, **when** sustentación, **then** se puede señalar el código/config.

## DoD

- [ ] Estructura creada en scaffold.
- [ ] Un CB o equivalente documentado.
- [ ] Timeouts por defecto en clientes.

## Fuera de alcance

Service mesh; multi-region failover.
