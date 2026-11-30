---
id: PRD-00
title: Desafío — Monitoreo RT de buses
status: draft
owner: humano
specs_dir: specs/00-desafio
depends_on: []
architecture: DEC-001-arquitectura-stack-runtime.html
---

# PRD-00 — Desafío (maestro + scope)

## Problema

Operadores necesitan **ver en tiempo real dónde están los buses**, administrar rutas/alertas y preguntar en lenguaje natural (ej. buses detenidos, velocidades). Los buses reportan ubicación desde la app de campo (~cada 3 s).

## Arquitectura (cerrada)

Ver **DEC-001** (diagramas C4 + secuencia). Resumen:

```text
RN / Monte Carlo → Go Ingest → Kafka (2 topics)
                    → Worker A → Cassandra HOT (última pos por bus_id) → FastAPI → React + LangChain
                    → Worker B → Postgres (simula Druid) → Metabase BI
```

- **Escritura / workers:** Go (goroutines, borde de seguridad).
- **Lectura operativa + agente:** FastAPI (Python) + LangChain tools → Cassandra.
- **React no habla con Cassandra** ni con Kafka.

## Objetivo del MVP

Slice vertical demoable en Compose:

1. Móvil (o Monte Carlo) envía ubicación ~3 s → Go → Kafka.  
2. Cassandra tiene **última localización por `bus_id`**.  
3. React mapa RT vía FastAPI (REST + SSE/WS).  
4. Chat LangChain grounded en Cassandra.  
5. Postgres + Metabase como BI (proxy de Druid).  
6. Offline-first móvil en el flujo de telemetría; k6; Terraform; auditoría IA; video.

## Scope IN

| # | Capacidad | PRD |
|---|-----------|-----|
| 1 | Ciclo de vida + Cassandra HOT + Postgres analítico | `10-DATOS` |
| 2 | Kafka 2 topics + Monte Carlo + k6 | `20-KAFKA-Y-SIMULACION` |
| 3 | Go ingest gateway | `30-GO-INGEST` |
| 4 | FastAPI lectura/SSE + LangChain | `40-API-FASTAPI` |
| 5 | Portal React (mapa, rutas, chat) | `50-WEB-REACT` |
| 6 | RN: ping 3 s + offline-first + CI básico | `60-MOBILE-REACT-NATIVE` |
| 7 | Workers Go A/B | specs bajo `10`/`20` + `apps/workers` |
| 8 | Metabase dashboards mínimos (definir KPIs en `10`) | `10` + infra |
| 9 | Compose local-first + Terraform selectivo | infra / bitácora |

## Scope OUT

- Druid/MSK reales bajo carga (se documentan como prod).
- Features móviles distintas al flujo de ubicación (dejar cerrada solo telemetría + offline sync).
- React → DB directo; FastAPI como borde de escritura de pings.
- RAG documental como fuente principal del agente.
- Control Tower / multi-cuenta / stores.

## Criterio de éxito (demo)

Mapa con buses vivos · pregunta LangChain con datos reales · BI Metabase con al menos 1–2 vistas · offline sync · entorno agéntico Cursor.

## PRDs hijos

**1 maestro + 6 hijos = 7 PRDs** (se agregó Go Ingest al set anterior).
