# Nota smoke k6 — T-015 / SPEC-20-04

**Fecha:** 2026-11-30  
**Target:** `http://host.docker.internal:8080` (Compose `fleet-go-ingest`)  
**Runner:** `docker run grafana/k6` · script `telemetry-chaos.js`

## Corrida PASS

| Parámetro | Valor |
|-----------|-------|
| VUS | 3 |
| DURATION | 30s |
| BUSES | 50 |
| THINK_MS | 100 |
| Exit | **0** (umbrales OK) |

| Métrica | Valor |
|---------|-------|
| http_reqs | 859 |
| p95 latency | ~5.3 ms |
| ok / dup / error | 731 / 88 / 39 (~85% / ~10% / ~5%) |
| k6_expected_202_ok | 100% |
| k6_expected_4xx_ok | 100% |

Artefacto auto: [`last-smoke.txt`](last-smoke.txt).

## Nota sobre corrida previa (FAIL controlado)

Sin `THINK_MS` (full blast, ~1k req/s) se cruzó `k6_expected_202_ok` (rate-limit / saturación local) y el summary no pudo escribir `results/` si el dir no existía. Mitigación: default `THINK_MS=100` + mkdir en README.

**No** se apuntó a MSK/Druid.
