---
name: correr-k6-local
description: >-
  Ejecuta k6 contra el stack local (cientos de buses, ~10% duplicados, ~5%
  errores), interpreta métricas e idempotencia. Usar al validar carga PRD-20
  o checklist de entrega — nunca contra MSK/Druid cloud.
disable-model-invocation: true
---

# Correr k6 local

## Antes

- Compose healthy (`levantar-compose-demo`).
- Target = Go ingest u endpoint local documentado (no cloud).

## Playbook

1. Script: `infra/k6/telemetry-chaos.js` (README en `infra/k6/`).
2. Parámetros env: `VUS`, `DURATION`, `BUSES`, `THINK_MS`, `BASE_URL`, `INGEST_TOKEN` (~10% dup, ~5% error).
3. Ejecutar vía `docker run grafana/k6` o k6 local; capturar p95 y rates `k6_expected_*`.
4. Correlacionar con workers: ¿Cassandra mantiene una sola “verdad” bajo dup?
5. PASS/FAIL vs umbrales del script (holgados MVP).
6. Dejar comando reproducible; nota en `infra/k6/results/` si aplica.

## No hacer

- Apuntar k6 a AWS MSK / APIs de pago.
- Duraciones que tumben la máquina sin avisar.
