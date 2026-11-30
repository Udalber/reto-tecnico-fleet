# infra/k6 — carga y caos (SPEC-20-04)

Script contra **Go ingest local** (`POST /v1/telemetry`).  
**No** apuntar a MSK / Druid / APIs cloud de pago — solo Compose (DEC-001).

## Escenario

| Mezcla | ~% | Comportamiento esperado |
|--------|----|-------------------------|
| Válidos nuevos | ~85% | `202`, `source=k6`, `idem_key` única |
| Duplicados | ~10% | misma `idem_key` reenviada → `202`; HOT no duplica filas por bus |
| Errores | ~5% | body inválido → `4xx` **o** sin auth → `401`/`403` |

## Variables de entorno

| Var | Default | Descripción |
|-----|---------|-------------|
| `BASE_URL` | `http://localhost:8080` | Go ingest (desde host). En Docker → `http://host.docker.internal:8080` |
| `INGEST_TOKEN` | _(requerido)_ | Mismo valor que `.env` — **no** hardcodear |
| `VUS` | `5` | Virtual users |
| `DURATION` | `30s` | Ej. `30s`, `2m` |
| `BUSES` | `100` | Buses lógicos `K6-001`… |
| `THINK_MS` | `100` | Pausa entre iters (ms). `0` = full blast (puede cruzar rate-limit) |

## Umbrales PASS/FAIL (holgados MVP)

Definidos en `telemetry-chaos.js` → `options.thresholds`:

- `http_req_duration` p95 `< 3000` ms
- `k6_expected_202_ok` rate `> 0.85` (paths válidos/dup)
- `k6_expected_4xx_ok` rate `> 0.80` (paths de error intencional)

Exit code **0** = PASS. Ajustar VUs/DURATION a la PC; el escenario sigue siendo válido.

## Comando — Docker (recomendado si no hay k6 local)

PowerShell (raíz del repo), stack Compose healthy:

```powershell
$token = (Get-Content .env | Where-Object { $_ -match '^INGEST_TOKEN=' }) -replace '^INGEST_TOKEN=',''
New-Item -ItemType Directory -Force -Path infra/k6/results | Out-Null
docker run --rm `
  -e INGEST_TOKEN="$token" `
  -e BASE_URL=http://host.docker.internal:8080 `
  -e VUS=3 `
  -e DURATION=30s `
  -e BUSES=50 `
  -e THINK_MS=100 `
  -v "${PWD}/infra/k6:/scripts" `
  grafana/k6 run /scripts/telemetry-chaos.js
```

Bash:

```bash
set -a; source .env; set +a
mkdir -p infra/k6/results
docker run --rm \
  -e INGEST_TOKEN="$INGEST_TOKEN" \
  -e BASE_URL=http://host.docker.internal:8080 \
  -e VUS=3 \
  -e DURATION=30s \
  -e BUSES=50 \
  -e THINK_MS=100 \
  -v "$PWD/infra/k6:/scripts" \
  --add-host=host.docker.internal:host-gateway \
  grafana/k6 run /scripts/telemetry-chaos.js
```

(`--add-host` ayuda en Linux; en Docker Desktop Windows/Mac suele bastar `host.docker.internal`.)

## Comando — k6 instalado en el host

```powershell
$token = (Get-Content .env | Where-Object { $_ -match '^INGEST_TOKEN=' }) -replace '^INGEST_TOKEN=',''
$env:INGEST_TOKEN = $token
$env:BASE_URL = "http://localhost:8080"
$env:VUS = "3"
$env:DURATION = "30s"
$env:BUSES = "50"
k6 run infra/k6/telemetry-chaos.js
```

## Post-check (opcional, tras corrida)

- Cassandra: una “verdad” por `bus_id` en `bus_latest` (dup no multiplica filas).
- Postgres: `telemetry_facts` sin duplicar por `idem_key`.

Skill: `.cursor/skills/correr-k6-local/`.

## Resultados demo

Tras un smoke, k6 escribe `infra/k6/results/last-smoke.txt` (si el volume monta `infra/k6`).  
Nota de corrida documentada: [`results/SMOKE-NOTE.md`](results/SMOKE-NOTE.md).
