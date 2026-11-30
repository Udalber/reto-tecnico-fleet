# Caso 004 — Un topic + FastAPI ingest vs dos topics + Go + borde de lectura

- **Fecha:** decisiones de arquitectura de runtime (DEC-001)
- **Qué sugirió la IA (en caliente):**
  1. Persistencia/eventos vía **un solo topic** Kafka.
  2. **FastAPI** como borde de escritura de telemetría (ingesta HTTP desde móvil/sim).
- **Por qué era deficiente / incompleto frente al stack pedido:**
  - Un topic mezcla caminos HOT (última posición) y analítico (hechos BI); complica consumidores, retención y semántica.
  - FastAPI en el write-path de pings ~3s concentra I/O de alta frecuencia en el mismo runtime que lectura/agente; el reto pide un borde de escritura claro y un stack donde Kafka alimente **fuentes distintas**.
- **Qué se forzó (criterio humano, tras challenge de conceptos del stack):**
  1. **Dos topics** (`HOT` + `ANALYTICS`) para alimentar Cassandra (última pos) y Postgres/Metabase (≈ Druid) por separado.
  2. **Toda la ingesta en Go** (`apps/go-ingest`); FastAPI solo lectura REST/SSE + LangChain.
  3. **Capa entre React y Cassandra:** la UI no habla con DBs ni Kafka; el mapa RT y el agente pasan por FastAPI.
  4. Alimentación demo/carga con **Monte Carlo** (y k6) sin depender solo del emulador móvil.
- **Resultado / estándar aplicado:** bordes de escritura/lectura cerrados (DEC-001); fan-out explícito; simulación controlada. Evidencia en compose, workers A/B, portal React, `apps/montecarlo`.
- **Evidencia:** `.cursor/decisiones/DEC-001-arquitectura-stack-runtime.html` · `infra/docker/docker-compose.yml` · `apps/go-ingest/` · `apps/api/` · `apps/montecarlo/`
