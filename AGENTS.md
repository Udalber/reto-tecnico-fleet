# AGENTS.md — Contrato del agente

Índice corto. Detalle de arquitectura → **DEC-001**. Detalle del entorno agéntico → **DEC-002**. No duplicar essays aquí.

## Proyecto

Monitoreo en tiempo real de **buses**: ping ~3s → Go → Kafka (2 topics) → Cassandra HOT + Postgres≈Druid → FastAPI (lectura + LangChain) → React; RN offline-first.

## Stack (cerrado)

| Escritura | Bus | HOT | Analítico | Lectura / IA | UI |
|-----------|-----|-----|-----------|--------------|-----|
| Go ingest + workers | Kafka HOT + ANALYTICS | Cassandra (última pos `bus_id`) | Postgres + Metabase | FastAPI + LangChain | React + RN |

## Mapa del repo

| Qué | Dónde |
|-----|--------|
| Producto / scope | `PRD/00`…`60` |
| Specs SDD | `specs/<prd>/` |
| Código | `apps/{go-ingest,workers,api,web,mobile}` |
| Infra | `infra/` (compose, k6, terraform) |
| Arquitectura | `.cursor/decisiones/DEC-001-arquitectura-stack-runtime.html` |
| Entorno agéntico | `.cursor/decisiones/DEC-002-entorno-trabajo-agentico.html` |
| Catálogo PRD/Specs | `.cursor/decisiones/DEC-003-PRD-specs.html` |
| Config ambiente | `.cursor/decisiones/DEC-004-configuracion-ambiente.html` |
| Orquestación agentes | `.cursor/decisiones/DEC-005-orquestacion-agentes.html` |
| Ciclos (resúmenes) | `.cursor/decisiones/DEC-006-ciclos-agentes.html` |
| Custom agents | `.cursor/agents/` (`implementer`, `reviewer`, `tester`, `architect`, `auditor-ia`) |
| To Do | `.cursor/decisiones/BITACORA.html` |
| Rules | `.cursor/rules/*.mdc` |
| Skills | `.cursor/skills/` (+ `.agents/skills/unslop`) |
| Hooks | `.cursor/hooks.json` |
| MCP | `.cursor/mcp.json` (+ Browser ya en Cursor) |
| Auditoría IA | `docs/auditoria-ia/` |

## Método (obligatorio)

1. Tomar ítem en bitácora → `doing` (capa humana).
2. Ciclo **DEC-005**: `implementer` → `reviewer` → `tester` → **OK humano** → `done`.
3. Leer PRD + spec + DEC-001 (skill `/ejecutar-spec`).
4. Reviewer: skill **code-review** + rule gate (PASS/FAIL).
5. Si se forzó un refactor anti-IA → agente `auditor-ia` / `docs/auditoria-ia/`.
6. Skills on-demand: `codigo-limpio`, `alimentar-bus-pruebas`, `levantar-compose-demo`, `correr-k6-local`, `crear-front-portal`, `/unslop`.

## No-negociables

- Escritura telemetría = **Go**; lectura/agente/mapa API = **FastAPI**; UI **no** habla con Kafka/Cassandra/Postgres.
- `safe-codegen` + hooks (shell peligroso / secretos en prompt).
- MCP Postgres/Docker = diagnóstico; **no** bypass de workers.
- Local-first (Compose); sin MSK/Druid bajo k6.
- Sin secrets en repo; no inventar scope fuera de PRD-00.
