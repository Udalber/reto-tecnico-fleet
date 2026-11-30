---
id: SPEC-40-03
title: Agente LangChain + tools Cassandra
prd: PRD-40
status: draft
depends_on: [SPEC-10-03, SPEC-10-04, SPEC-40-04]
---

# SPEC-40-03 — LangChain agente

## Objetivo

Chat NL grounded en HOT vía tools (no RAG documental como fuente principal).

## Endpoint

| Método | Path | Body (mínimo) | Response |
|--------|------|---------------|----------|
| `POST` | `/v1/agent/query` | `{ "question": "string" }` | `{ "answer": "string", "tool_traces"?: [...] }` |

`tool_traces` opcional en MVP (útil para demo/auditoría).

## Tools MVP (solo lectura)

| Tool | Entrada | Salida shape |
|------|---------|--------------|
| `get_bus_state` | `bus_id` | `agent.tool.bus_state.v1` |
| `list_stopped_buses` | `min_minutes` (default 20) | lista de bus_state |
| `list_buses` | opcional filtro | lista breve |

Reglas (`langchain-tools` rule):

- Sin writes, sin Kafka, sin Postgres/Metabase.
- Sin invocar agente en cada tick SSE.
- No inventar `bus_id` que tools no devolvieron.

## Preguntas demo (aceptación)

1. “¿Qué buses llevan detenidos más de 20 minutos?” → usa `list_stopped_buses`.
2. “¿Dónde está el BUS-042?” → `get_bus_state`.
3. Pregunta sin datos → respuesta honesta (“no hay buses detenidos”), no alucinación de IDs.

## Aislamiento

- Ideal: ejecutar LLM/tools fuera del hot path SSE (mismo proceso OK si no bloquea event loop; preferir `async` + timeouts).
- API key LLM solo por env.

## Aceptación

1. **Given** HOT con un bus `stopped` > 20 min, **when** pregunta detenidos, **then** el `bus_id` aparece y hubo tool call.
2. **Given** pregunta por bus inexistente, **when** tool no encuentra, **then** answer no inventa coordenadas.
3. **Given** tool Postgres, **when** se revisa código, **then** no existe.

## DoD

- [ ] LangChain/LangGraph (o equivalente) integrado.
- [ ] ≥2 tools reales sobre Cassandra.
- [ ] Documentar modelo/provider en `.env.example`.

## Fuera de alcance

Fine-tuning; multi-agent swarm; RAG de PDFs como fuente de flota.
