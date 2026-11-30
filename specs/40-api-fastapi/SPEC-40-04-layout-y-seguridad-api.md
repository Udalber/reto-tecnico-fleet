---
id: SPEC-40-04
title: Layout Clean Architecture y seguridad API lectura
prd: PRD-40
status: draft
depends_on: [SPEC-40-01, SPEC-40-02, SPEC-40-03]
---

# SPEC-40-04 — Layout y seguridad API

## Objetivo

Estructura del servicio y controles básicos (más ligeros que Go ingest; sigue siendo borde público hacia el browser).

## Layout

```text
apps/api/
  app/main.py
  app/api/           # routers
  app/application/   # use cases
  app/domain/        # entities/ports
  app/infrastructure/  # cassandra, llm
```

- Domain sin `fastapi`, `langchain`, drivers.
- Routers delgados.

## Seguridad básica

| Control | MVP |
|---------|-----|
| Sin `POST /telemetry` | 404 o router inexistente |
| CORS | Allow origin del portal (env `CORS_ORIGINS`) |
| Auth lectura | Opcional: mismo estilo API-Key para demo; si público local, documentar riesgo |
| LLM key | Solo env; nunca en repo |
| Timeouts | HTTP client LLM + Cassandra |
| Errores | Sin stack trace al cliente |
| PII | No loguear streams completos de posiciones en info |

## Health

- `GET /healthz` → 200
- `GET /readyz` → 200 si Cassandra reachable (o degraded documentado)

## Aceptación

1. **Given** POST telemetría a FastAPI, **when** se intenta, **then** no hay endpoint de escritura de flota.
2. **Given** domain package, **when** se importan módulos, **then** no hay dependencia circular a FastAPI.
3. **Given** `.env.example`, **when** se revisa, **then** aparecen vars LLM/Cassandra/CORS sin secretos reales.

## DoD

- [ ] Estructura creada en scaffold.
- [ ] Checklist seguridad lectura cumplido o explícitamente waived en README local-only.

## Fuera de alcance

Auth JWT completa de operadores; RBAC.
