---
id: PRD-40
title: FastAPI — lectura operativa + agente LangChain
status: draft
owner: humano
specs_dir: specs/40-api-fastapi
depends_on: [PRD-00, PRD-10, PRD-30]
---

# PRD-40 — FastAPI (lectura + agente)

Capa intermedia: React y el chat **solo** hablan con FastAPI. FastAPI lee **Cassandra HOT**.  
Shapes: `buses.*.v1` y `agent.tool.bus_state.v1` (SPEC-10-03). **No** recibe pings de telemetría (Go).

## Scope IN

| Capacidad | Notas |
|-----------|--------|
| REST snapshot / listado buses | `buses.list.v1` |
| SSE (preferido) o WS para mapa RT | stream de `buses.position.v1` |
| `POST` agente NL | LangChain + tools solo lectura Cassandra |
| Tools MVP | estado por bus, detenidos > N min, top speed / listado moving |
| Health | `/healthz` |
| Layout Clean Architecture | `apps/api` — domain sin FastAPI/LangChain |
| Seguridad básica API lectura | token/API opcional demo, sin `POST /telemetry` |

## Scope OUT

- Escritura telemetría; Postgres/Metabase como fuente del mapa; RAG documental como fuente principal; GraphQL.

## Specs hijas

| Spec | Contenido |
|------|-----------|
| `SPEC-40-01-rest-lectura` | GET snapshot/listado |
| `SPEC-40-02-sse-mapa` | Stream tiempo real |
| `SPEC-40-03-langchain-agente` | Chat + tools |
| `SPEC-40-04-layout-y-seguridad-api` | Estructura, auth lectura, no-write |
