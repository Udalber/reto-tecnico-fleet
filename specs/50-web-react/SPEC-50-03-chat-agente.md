---
id: SPEC-50-03
title: Chat UI → agente FastAPI
prd: PRD-50
status: draft
depends_on: [SPEC-40-03, SPEC-50-04]
---

# SPEC-50-03 — Chat agente

## Objetivo

UI de chat conectada a `POST /v1/agent/query` (brief F-C2). Respuestas **grounded**; no inventar flota en el cliente.

## Comportamiento

1. Input texto + botón enviar (Enter envía).
2. Request: `{ "question": "<texto>" }` a FastAPI.
3. Mostrar historial local de la sesión (array en memoria; persistencia no requerida).
4. Estados por mensaje: `sending` | `done` | `error`.
5. Render de `answer` como **texto plano** (o markdown sanitizado). **Prohibido** `dangerouslySetInnerHTML` con HTML crudo del LLM (`safe-codegen`).
6. Opcional MVP: mostrar `tool_traces` colapsables si el API los devuelve (útil en demo/auditoría).

## Preguntas demo (alineadas SPEC-40-03)

- “¿Qué buses llevan detenidos más de 20 minutos?”
- “¿Dónde está el BUS-042?”

## Aceptación

1. **Given** API agente up + HOT con detenidos, **when** pregunta detenidos, **then** la UI muestra respuesta que incluye `bus_id` reales (no inventados en React).
2. **Given** API 5xx / timeout, **when** envía, **then** mensaje de error en el hilo; no se pierde el historial previo.
3. **Given** respuesta con HTML sospechoso, **when** se renderiza, **then** no se inyecta HTML sin sanitizar.

## DoD

- [ ] Panel chat usable en demo junto al mapa.
- [ ] Solo llama FastAPI; sin tools locales de flota.

## Fuera de alcance

Streaming token-a-token del LLM; multi-sesión autenticada; voz.
