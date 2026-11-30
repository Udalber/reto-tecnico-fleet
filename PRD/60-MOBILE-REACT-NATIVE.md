---
id: PRD-60
title: App conductor — telemetría ~3s + offline-first
status: draft
owner: humano
specs_dir: specs/60-mobile-react-native
depends_on: [PRD-00, PRD-30]
---

# PRD-60 — Mobile React Native

Cerrar el flujo de campo: enviar ubicación del bus **cada ~3 s** al **Go Ingest** (`POST /v1/telemetry`, contrato `telemetry.event.v1`, `source=mobile`).  
**Offline-first** + sync en lote. Stack MVP: **Expo (React Native)** + SQLite (o AsyncStorage si el volumen de cola es mínimo y documentado).

## Scope IN

| Capacidad | Notas |
|-----------|--------|
| Ping periódico | GPS → body v1 → Go cada ~3 s |
| Auth ingest | Bearer / API-Key desde env/config (no hardcode en repo) |
| Offline queue | Persistencia local si no hay red o 5xx |
| Sync en lote | Al reconectar: drenar cola respetando orden / idem_key |
| CI móvil básico | GitHub Actions y/o Fastlane archivos presentes |

## Scope OUT

- Resto de features de producto móvil (rutas, chat, mapa conductor).
- Publicación en stores.
- Sustituir Monte Carlo / k6 (son complementarios).
- Kafka directo desde el dispositivo.
- Telemetría vía FastAPI.

## Specs hijas

| Spec | Contenido |
|------|-----------|
| `SPEC-60-01-ping-telemetria` | Intervalo, GPS, POST Go, contrato v1 |
| `SPEC-60-02-offline-sync` | Cola local + drain al reconectar |
| `SPEC-60-03-layout-y-ci` | `apps/mobile`, config, GH Actions / Fastlane |
