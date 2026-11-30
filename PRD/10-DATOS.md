---
id: PRD-10
title: Arquitectura de datos — ciclo de vida, contratos JSON, Cassandra HOT, Postgres BI
status: draft
owner: humano
specs_dir: specs/10-datos
depends_on: [PRD-00]
---

# PRD-10 — Datos

Orden de diseño: **ciclo de vida → qué datos se recolectan → contratos JSON → diccionario/gobernanza → modelo Cassandra HOT → modelo Postgres (≈Druid) → KPIs BI**.

Los contratos de **escritura** (telemetría) y de **lectura operativa** (FastAPI → React / tools LangChain) viven aquí como **contratos de datos**. El ruteo HTTP/SSE concreto se implementa en PRD-40; el shape JSON se fija en este PRD.

---

## 1. Ciclo de vida del dato

Estados: `born` → `in_transit` → `validated` → `hot` y/o `analytics` → `expired`.

### Nacimiento (`born`) — dos caminos válidos

| Origen | Camino | Uso |
|--------|--------|-----|
| App móvil (prod) | RN → **Go ingest** → Kafka | Camino real |
| Monte Carlo (pruebas / demo) | **A)** Monte Carlo → **Go ingest** (simula muchos celulares) → Kafka | Preferido: ejercita el mismo borde de seguridad |
| Monte Carlo (pruebas) | **B)** Monte Carlo → **Kafka directo** (mismo contrato JSON) | Atajo de lab si se documenta; no sustituye A en demo “borde real” |

Reglas:

1. Nada es oficial para mapa/agente hasta `validated` → `hot`.
2. Duplicados (k6 ~10%) no crean doble verdad en `hot` (`idem_key` / last-write-wins documentado).
3. Errores (~5%) no corrompen stores; van a drop métricas o DLQ liviana.
4. LangChain y FastAPI **solo leen** `hot` (Cassandra), no inventan buses.
5. Metabase lee `analytics` (Postgres), **no** es el mapa RT.

---

## 2. Qué datos se recolectan (mínimo MVP)

Por cada ping de bus (~3 s):

| Campo | Descripción | Obligatorio |
|-------|-------------|-------------|
| `bus_id` | Identificador del bus | Sí |
| `ts` | Timestamp del punto (ISO-8601 o epoch ms; fijar en contrato) | Sí |
| `lat`, `lon` | Coordenadas WGS84 | Sí |
| `idem_key` | Clave de idempotencia del evento | Sí |
| `speed_kmh` | Velocidad reportada o calculada en origen | Recomendado (Monte Carlo la emite) |
| `heading_deg` | Rumbo opcional | No |
| `source` | `mobile` \| `montecarlo` \| `k6` | Sí |
| `route_id` | Línea/ruta si aplica | No (MVP) |

Derivados en **HOT** (Worker A, no vienen crudos del móvil necesariamente):

| Campo | Uso |
|-------|-----|
| `updated_at` | Última escritura HOT |
| `motion_status` | `moving` \| `stopped` \| `unknown` |
| `stopped_since` | Para “detenido > 20 min” (materializado) |

---

## 3. Contratos JSON (obligatorios)

Todos los contratos de datos del MVP se publican como **JSON Schema** (o JSON de ejemplo + schema) bajo `packages/shared/contracts/` (o `specs/10-datos/contracts/` hasta existir packages).

| Contrato | Dirección | Consumidores |
|----------|-----------|--------------|
| `telemetry.event.v1` | Productor → Go → Kafka → workers | Go, workers, Monte Carlo, k6 |
| `buses.position.v1` | FastAPI → React (snapshot/SSE item) | Portal mapa |
| `buses.list.v1` | FastAPI → React | Listado / rutas mínimas |
| `agent.tool.bus_state.v1` | Shape que exponen tools LangChain (lectura HOT) | Agente (interno; estable) |

Cassandra no usa SQL DDL de gobernanza relacional, pero **sí** tiene modelo CQL versionado + diccionario. Postgres **sí** lleva DDL + diccionario + vistas KPI.

---

## 4. Diccionario de datos y gobernanza (ligera)

Spec dedicada:

- Diccionario: nombre, tipo, unidad, PII (sí/no), retención, owner.
- Gobernanza MVP: versionado de contratos (`v1`), compatibilidad backward en el timebox, PII (ubicación = sensible; no loguear en claro en demos públicas), retención HOT vs analytics, quién puede escribir (solo workers tras Kafka).

No es un programa de data governance corporativo; es lo mínimo **senior y auditables**.

---

## 5. Cassandra HOT (Worker A)

- Tabla/acceso eficiente: **última localización por `bus_id`** (obligatorio).
- Serie corta opcional (TTL / últimas N) si hace falta velocidad en ventana.
- Idempotencia ante duplicados.
- Fuente de FastAPI lectura + tools LangChain.

## 6. Postgres analítico (Worker B — simula Druid)

- Hechos (eventos o filas densas) + vistas/SQL para Metabase.
- KPIs MVP (cerrar en spec): p.ej. buses inactivos, speed promedio por hora, conteo pings por `source`.

## Scope OUT

Druid real, lake/WH corporativo, Cassandra multi-DC, contratos GraphQL, PII hashing avanzado.

## Specs hijas (`specs/10-datos/`)

| Spec | Contenido |
|------|-----------|
| `SPEC-10-01-lifecycle` | Estados + nacimientos A/B + reglas hot/analytics |
| `SPEC-10-02-recoleccion-y-diccionario` | Qué se recolecta + diccionario + gobernanza ligera |
| `SPEC-10-03-contratos-json` | Schemas JSON: event + lectura FastAPI→React + tool shapes |
| `SPEC-10-04-cassandra-hot` | Modelo CQL / última pos / detenidos materializados |
| `SPEC-10-05-postgres-bi` | DDL Postgres + KPIs Metabase |

Detalle de topics Kafka → PRD-20. Implementación Go/FastAPI → PRD-30/40.
