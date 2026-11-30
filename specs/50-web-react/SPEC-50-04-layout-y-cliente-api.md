---
id: SPEC-50-04
title: Layout Vite y cliente FastAPI
prd: PRD-50
status: draft
depends_on: [SPEC-40-01, SPEC-40-02, SPEC-40-03]
---

# SPEC-50-04 — Layout y cliente API

## Objetivo

Estructura del portal y borde HTTP/SSE único hacia FastAPI.

## Layout

```text
apps/web/
  src/
    api/           # fetch REST + EventSource; tipos de contratos
    features/      # map | buses | chat (UI + hooks)
    shared/        # UI mínima, utils
    App.tsx
  index.html
  vite.config.ts
  .env.example     # VITE_API_BASE_URL=
```

- Sin imports a Kafka/Cassandra/Postgres/Go.
- Tipos alineados a `buses.*.v1` (generados o a mano; no inventar campos).

## Env

| Var | Uso |
|-----|-----|
| `VITE_API_BASE_URL` | Origen FastAPI (ej. `http://localhost:8000`) |

CORS lo resuelve FastAPI (`CORS_ORIGINS`, SPEC-40-04).

## Seguridad UI

- No secrets de LLM ni ingest token en el bundle web.
- No loguear streams completos de posiciones en consola en prod build.
- Errores de red: mensaje genérico al usuario.

## Aceptación

1. **Given** repo, **when** se inspecciona `apps/web`, **then** no hay cliente Kafka/Cassandra/Go ingest.
2. **Given** `.env.example`, **when** se lee, **then** solo vars públicas de browser (base URL).
3. **Given** build, **when** se busca `INGEST_TOKEN` / LLM keys, **then** no aparecen.

## DoD

- [ ] Scaffold Vite+TS listo para SPEC-50-01..03.
- [ ] README corto de `npm run dev` apuntando a FastAPI.

## Fuera de alcance

SSR Next.js; i18n; PWA offline del portal.
