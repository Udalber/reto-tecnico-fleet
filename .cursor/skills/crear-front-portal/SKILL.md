---
name: crear-front-portal
description: >-
  Playbook para crear o extender el portal React (mapa RT, listado/rutas,
  chat agente) consumiendo solo FastAPI. Usar al scaffold del web o al
  implementar specs de PRD-50.
disable-model-invocation: true
---

# Crear / extender front portal (React)

## Antes

- Leer `PRD/50-WEB-REACT.md`, DEC-001 §4.2, rule `ui-clients`.
- Confirmar contratos FastAPI (`GET /v1/buses`, SSE `/v1/stream/positions`, `POST /v1/agent/query`).
- Specs: `specs/50-web-react/SPEC-50-01` … `SPEC-50-04`.

## Layout canónico (`apps/web`)

```text
apps/web/
  src/
    api/           # fetch REST + EventSource; tipos buses.*.v1
    features/      # map | buses | chat
    shared/        # badge SSE, formatters
    App.tsx
  index.html
  vite.config.ts
  Dockerfile       # multi-stage → nginx :80
  nginx.conf
  .env.example     # VITE_API_BASE_URL=
```

Compose: servicio `web` en `infra/docker/docker-compose.yml` (host `5173` → nginx 80).

## Playbook

1. Cliente HTTP/SSE solo hacia FastAPI (`VITE_API_BASE_URL`).
2. **Mapa RT:** `GET /v1/buses` + `EventSource` `event: snapshot`; estados `idle|connecting|live|error` + backoff.
3. **Listado/alertas:** mismo store; badge detenidos (`motion_status === "stopped"`); click → centrar mapa.
4. **Chat:** `POST /v1/agent/query` `{ question }`; si **501** mostrar waiver LLM; texto plano (no `dangerouslySetInnerHTML`).
5. Verificar: `npm run build`; Compose `up web`; browser o `curl` static.

## No hacer

- Polling a Metabase/Postgres para el mapa.
- Llamar a Go ingest desde el portal.
- Inventar posiciones si el stream falla.
- Secrets LLM / `INGEST_TOKEN` en el bundle.
