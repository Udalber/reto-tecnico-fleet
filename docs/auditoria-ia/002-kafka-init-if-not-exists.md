# Caso 002 — kafka-init `--if-not-exists` (Compose / Redpanda)

- **Fecha:** 2026-11-29 (infra docker topics)
- **Qué sugirió la IA:** `rpk topic create ... --if-not-exists` al estilo flags de otros CLIs Kafka.
- **Por qué era deficiente:** en **Redpanda rpk v24** ese flag no existe; el one-shot `kafka-init` fallaba o era frágil al recrear el stack, bloqueando `depends_on` de go-ingest/workers.
- **Qué se forzó:** `rpk topic create ... || true` + verificación con `rpk topic list | grep`; comentario en Compose documentando la incompatibilidad.
- **Resultado / estándar aplicado:** init idempotente sin flags inventados; alinear docs de librería/CLI reales (Context7 / man rpk) antes de copiar patrones “Kafka genérico”.
- **Evidencia:** `infra/docker/docker-compose.yml` (servicio `kafka-init`)
