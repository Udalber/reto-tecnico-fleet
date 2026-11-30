---
id: SPEC-20-02
title: Semántica de produce (fan-out) y consumo
prd: PRD-20
status: draft
depends_on: [SPEC-20-01, SPEC-10-03, SPEC-10-01]
---

# SPEC-20-02 — Produce y consumo

## Objetivo

Definir el *qué* del fan-out y del consumo seguro. Implementación Go → PRD-30; reglas alineadas a `go-writepath`.

## Produce (Go ingest — camino A)

1. Validar request contra `telemetry.event.v1` (o subset HTTP → evento).
2. **Doble produce** atómico en la medida de lo posible:
   - `fleet.telemetry.hot.v1`
   - `fleet.telemetry.analytics.v1`
3. Misma key (`bus_id`) y mismo value JSON en ambos.
4. Responder al cliente **202** solo si al menos la política de fan-out definida se cumplió:
   - **Política MVP:** ambos produces OK → 202; si uno falla → **error** al cliente + log (no silenciar fallo parcial).
5. No escribir Cassandra/Postgres desde el gateway.

## Consumo (workers)

| Worker | Topic | Tras persistir OK |
|--------|-------|-------------------|
| A | hot | Commit/ack offset |
| B | analytics | Commit/ack offset |

1. Commit **después** de persistir con éxito (SPEC-10-04/05).
2. Reintentos con backoff; no drop silencioso de errores de schema.
3. Worker A no escribe Postgres; Worker B no escribe Cassandra.

## Aceptación

1. **Given** POST válido a Go, **when** produce OK, **then** el mismo `idem_key` es consumible en **ambos** topics.
2. **Given** fallo de broker en el segundo produce, **when** Go responde, **then** no es 202 silencioso (error o política documentada + métrica).
3. **Given** Worker A caído, **when** Go produce, **then** mensajes quedan en topic (desacople); al recuperar A, HOT se pone al día.
4. **Given** mensaje inválido, **when** worker consume, **then** no persiste; log/métrica.

## DoD

- [ ] Casos A–D cubiertos en tests o checklist de demo.
- [ ] Código Go (cuando exista) no contradice esta spec.

## Fuera de alcance

Exactly-once transaccional Kafka completo; outbox pattern (nice-to-have documentable).
