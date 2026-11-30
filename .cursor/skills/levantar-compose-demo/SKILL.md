---
name: levantar-compose-demo
description: >-
  Runbook para levantar Docker Compose local-first (Kafka, Cassandra, Postgres,
  Metabase, Go, FastAPI, web), validar health y documentar mockeos. Usar al
  bootstrap, si el entorno está roto, o antes de demo/k6.
disable-model-invocation: true
---

# Levantar Compose (demo local)

## Playbook

1. Leer `infra/docker` (o path compose del repo) y `.env.example`.
2. No inventar MSK/Druid/Keyspaces; stack = DEC-001 local-first.
3. `docker compose up` (perfil demo si existe); respetar healthchecks/orden.
4. Verificar puertos/health: Kafka, Cassandra, Postgres, ingest Go, FastAPI, web, Metabase.
5. Anotar qué está mockeado vs real.
6. Comandos `up` / `down` / logs en la respuesta (y README si falta).
7. Si falla un servicio: diagnóstico corto + fix mínimo (no reescribir arquitectura).

## No hacer

- Levantar cloud de pago “para que funcione”.
- Commitear `.env` con secretos.
