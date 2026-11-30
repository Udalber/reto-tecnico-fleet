---
id: PRD-50
title: Portal React — mapa RT, rutas, chat
status: draft
owner: humano
specs_dir: specs/50-web-react
depends_on: [PRD-00, PRD-40]
---

# PRD-50 — Web React

Portal de administración: **mapa en tiempo real**, listado/alertas mínimas y **chat** con el agente.  
Cliente **solo FastAPI** (REST + SSE + `POST` agente). Stack: **React + Vite (SPA)** + TypeScript. Mapa: **Leaflet** (o MapLibre; MVP sin API key de pago).

## Scope IN

| Capacidad | Notas |
|-----------|--------|
| Mapa RT | Snapshot `GET /v1/buses` + SSE `GET /v1/stream/positions` |
| Listado / rutas | Tabla o panel mínimo demeable (`buses.list.v1`) |
| Alertas básicas | UI de detenidos / estados desde datos HOT (no Metabase) |
| Chat agente | Formulario → `POST /v1/agent/query`; respuesta grounded |
| Reconexión SSE | Visible: connecting / live / error + retry |
| Layout cliente | `apps/web` — capa `api-client` vs UI |

## Scope OUT

- Conexión directa a Cassandra, Kafka, Postgres, Go ingest o Metabase embebido como mapa.
- Design system completo; auth de operadores JWT/RBAC.
- Next.js SSR (no aporta al dashboard SSE en este MVP).

## Specs hijas

| Spec | Contenido |
|------|-----------|
| `SPEC-50-01-mapa-rt` | Snapshot + SSE + markers + reconexión |
| `SPEC-50-02-listado-y-alertas` | Listado buses / alertas detenidos |
| `SPEC-50-03-chat-agente` | UI chat → FastAPI |
| `SPEC-50-04-layout-y-cliente-api` | Estructura Vite, env, reglas UI |
