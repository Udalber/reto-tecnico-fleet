---
id: SPEC-40-02
title: SSE mapa en tiempo real
prd: PRD-40
status: draft
depends_on: [SPEC-40-01, SPEC-10-03]
---

# SPEC-40-02 — SSE mapa

## Objetivo

Empujar actualizaciones de posición al portal React sin que React toque Cassandra.

## Endpoint

| Método | Path | Content-Type |
|--------|------|----------------|
| `GET` | `/v1/stream/positions` | `text/event-stream` |

### Eventos

- Nombre sugerido: `position` (o `message` con JSON).
- Data: un `buses.position.v1` **o** batch `{ "buses": [ ... ] }` documentado — **MVP: un evento = un bus** o snapshot periódico; elegir uno y fijarlo:

**Política MVP:** cada 2–5 s emitir snapshot ligero de cambios **o** full list acotada; mínimo viable = poll Cassandra y SSE del listado cada N segundos (documentar N). Mejor: hub in-process actualizado si más adelante Worker publica; no obligatorio en v1.

## Comportamiento

1. Headers: `Cache-Control: no-cache`, disable proxy buffer si aplica.
2. Heartbeat/comment SSE cada ≤15 s para mantener conexión.
3. Reconexión: cliente usa `EventSource`; servidor no exige `Last-Event-ID` en MVP.
4. No bloquear el event loop con I/O sync.
5. WebSocket solo si SSE no alcanza; preferir SSE (brief lo permite).

## Aceptación

1. **Given** cliente SSE conectado, **when** HOT cambia (nuevo ping), **then** en ≤ N+margen se refleja en el stream (N = intervalo documentado).
2. **Given** Cassandra lenta, **when** stream activo, **then** no tumba todo el proceso API (timeouts).
3. **Given** React, **when** consume, **then** parsea JSON conforme contrato posición/list.

## DoD

- [ ] Endpoint SSE funcional en demo.
- [ ] Intervalo/N documentado en README.
- [ ] Skill `crear-front-portal` puede apuntar a este path.

## Fuera de alcance

Redis pub/sub multi-réplica (nice si hay varias instancias).
