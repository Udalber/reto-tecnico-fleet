---
id: SPEC-10-03
title: Contratos JSON de datos (escritura + lectura)
prd: PRD-10
status: draft
---

# SPEC-10-03 — Contratos JSON

## Objetivo

Publicar y versionar los contratos de datos en JSON Schema. HTTP/SSE (paths) → PRD-40; aquí solo **shapes**.

## Archivos canónicos

Carpeta: `specs/10-datos/contracts/`

| Contrato | Archivo | Dirección |
|----------|---------|-----------|
| Telemetría (escritura) | `telemetry.event.v1.schema.json` | Móvil / Monte Carlo / k6 → Go → Kafka → workers |
| Ejemplo evento | `telemetry.event.v1.example.json` | Fixtures |
| Posición (lectura) | `buses.position.v1.schema.json` | FastAPI → React (REST item / SSE) |
| Listado | `buses.list.v1.schema.json` | FastAPI → React snapshot |
| Tool agente | `agent.tool.bus_state.v1.schema.json` | LangChain ← Cassandra HOT |

Cuando exista `packages/shared`, **copiar o generar** desde esta carpeta (fuente de verdad inicial = specs).

## Aceptación

1. **Given** un JSON de ejemplo de telemetría, **when** se valida contra `telemetry.event.v1`, **then** es válido.
2. **Given** un evento sin `idem_key`, **when** se valida, **then** es inválido.
3. **Given** FastAPI responde snapshot, **when** se valida el body, **then** cumple `buses.list.v1`.
4. **Given** un tool del agente, **when** serializa estado HOT, **then** cumple `agent.tool.bus_state.v1` (incluye `stopped_minutes` opcional calculado).
5. **Given** un campo nuevo, **when** se agrega, **then** se actualiza schema + SPEC-10-02 diccionario.

## DoD

- [ ] Los 4 schemas + 1 example existen en repo.
- [ ] PRD-20/30/40 referencian estos contratos (no reinventan campos).
- [ ] Tests futuros de validación pueden apuntar a estos archivos.

## Fuera de alcance

OpenAPI completa, Avro/Protobuf, Schema Registry corporativo.
