---
id: SPEC-60-03
title: Layout apps/mobile y CI básico
prd: PRD-60
status: draft
depends_on: [SPEC-60-01, SPEC-60-02]
---

# SPEC-60-03 — Layout y CI

## Objetivo

Estructura del cliente móvil y evidencia de automatización (brief F-D3).

## Layout

```text
apps/mobile/
  app/                 # o src/ — pantallas Expo Router / RN
  src/
    telemetry/         # build event v1, interval, client HTTP
    offline/           # queue + drain
    config/            # base URL, bus_id (no secrets en git)
  .env.example         # GO_INGEST_BASE_URL, BUS_ID (token vía EAS secret / local)
  README.md            # cómo correr + offline demo
```

- Solo habla con Go ingest para telemetría.
- Sin dependencias a FastAPI/Kafka/Cassandra como productores.

## CI / Fastlane

Mínimo creíble (al menos **uno** de):

| Opción | Entrega |
|--------|---------|
| GitHub Actions | Workflow: `lint` y/o `typecheck` y/o `expo export` / test smoke |
| Fastlane | `Fastfile` + lane `build` o `lint` documentado (aunque el build real sea local) |

No se exige publicar en stores ni certificados de producción en el repo.

## Seguridad

- `INGEST_TOKEN` solo env / secrets CI; `.gitignore` cubre `.env`.
- No loguear lat/lon a nivel info en loop (debug ok local).

## Aceptación

1. **Given** `apps/mobile`, **when** se revisa, **then** existe cliente HTTP solo hacia Go para pings.
2. **Given** CI o Fastlane, **when** se abre el archivo, **then** hay al menos un job/lane documentado en README.
3. **Given** `.env.example`, **when** se lee, **then** no contiene tokens reales.

## DoD

- [ ] Scaffold Expo/RN listo para SPEC-60-01/02.
- [ ] Archivo(s) CI/Fastlane presentes + mención en README mobile.

## Fuera de alcance

EAS Submit a stores; CodePush; Detox E2E completo.
