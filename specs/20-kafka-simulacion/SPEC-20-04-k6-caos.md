---
id: SPEC-20-04
title: k6 carga y caos (dup + errores)
prd: PRD-20
status: draft
depends_on: [SPEC-20-01, SPEC-10-04, SPEC-10-05]
---

# SPEC-20-04 — k6 caos

## Objetivo

Ejercer carga contra **Go ingest** local con cientos de buses simulados, inyección de **~10% duplicados** y **~5% errores**, y verificar que los stores no se corrompen.

## Target

- Base URL Go ingest local (Compose), p.ej. `http://localhost:8080` (puerto a fijar en infra).
- **Prohibido** apuntar a MSK / APIs cloud de pago para esta spec.

## Escenario

| Parámetro | Valor MVP |
|-----------|-----------|
| Buses lógicos | 100–300 (flag) |
| Duración | 1–3 min (ajustable a la PC) |
| Payload | `telemetry.event.v1` (`source=k6`) |
| Duplicados | ~10% de requests reenvían misma `idem_key` |
| Errores | ~5% body inválido o path/método incorrecto a propósito |

Skill: `correr-k6-local`.

## Métricas a capturar

- Throughput (req/s), p95 latencia, tasa HTTP error.
- Post-check: count distinct `bus_id` en Cassandra latest ≈ buses válidos (no × duplicados).
- Post-check: `telemetry_facts` no tiene filas duplicadas por `idem_key`.

## Aceptación

1. **Given** Compose healthy, **when** corre k6 con dup 10%, **then** HOT no duplica filas por bus; `last_idem_key` refleja dedup.
2. **Given** 5% payloads inválidos, **when** termina, **then** Go responde 4xx (o rechazo) y workers no persisten basura.
3. **Given** el script en `infra/k6/`, **when** se lee README, **then** el comando es reproducible.
4. **Given** máquina limitada, **when** se bajan VUs, **then** el escenario sigue siendo válido (parámetros documentados).

## DoD

- [ ] Script k6 en repo.
- [ ] Umbrales PASS/FAIL documentados (aunque sean holgados al inicio).
- [ ] Resultados de una corrida demo guardables (log o nota en entrega).

## Fuera de alcance

Chaos Mesh / matar brokers; soak tests de horas.
