---
id: SPEC-20-03
title: Generador Monte Carlo de flota
prd: PRD-20
status: draft
depends_on: [SPEC-10-03, SPEC-20-01, SPEC-10-01]
---

# SPEC-20-03 — Monte Carlo

## Objetivo

Generar telemetría sintética realista para demo y pruebas, conforme a `telemetry.event.v1`, con modos A/B.

## Parámetros MVP (defaults)

| Parámetro | Default sugerido | Notas |
|-----------|------------------|-------|
| `buses` | 50–200 | Configurable por flag |
| `interval_ms` | ~3000 | Simula ping móvil |
| `center` | lat/lon ciudad demo (ej. Bogotá) | Fijar en config |
| `radius_km` | 5–15 | Movimiento acotado |
| `stop_probability` | 0.05–0.15 por tick | Genera detenidos |
| `speed_kmh` | distribución (ej. 0–50) | Incluir en JSON |
| `source` | `montecarlo` | Obligatorio |

## Comportamiento estocástico

1. Cada bus tiene posición inicial aleatoria en el radio.
2. Por tick: o se mueve (ruido gaussiano / rumbo) o queda `speed_kmh ≈ 0` (parada).
3. `idem_key` = estable y única por evento, p.ej. `{bus_id}:{ts}:{nonce}` o hash documentado.
4. `ts` ISO-8601 UTC.
5. Opcional: asignar `route_id` sintético (R1…Rn).

## Modos de salida

| Modo | Flag sugerido | Destino |
|------|---------------|---------|
| **A** | `--mode=go` (default) | HTTP POST al Go ingest |
| **B** | `--mode=kafka` | Produce directo a ambos topics |

Skill relacionada: `alimentar-bus-pruebas`.

## Aceptación

1. **Given** Monte Carlo modo A 30s con 20 buses, **when** termina, **then** Cassandra tiene ≤20 filas latest y Postgres hechos con `source=montecarlo`.
2. **Given** modo B, **when** corre, **then** mismos contratos en topics (documentado como lab).
3. **Given** un bus en parada prolongada, **when** Worker A aplica motion rules, **then** puede aparecer como `stopped` (enlace SPEC-10-04).
4. **Given** output JSON, **when** se valida con schema v1, **then** 100% válidos (o inválidos solo si se pide modo caos aparte).

## DoD

- [ ] Binario/script en `scripts/` o `apps/` con flags documentados.
- [ ] README: cómo lanzar modo A para demo.
- [ ] No requiere móvil físico.

## Fuera de alcance

Simulación de tráfico real OSM; ML de trayectorias.
