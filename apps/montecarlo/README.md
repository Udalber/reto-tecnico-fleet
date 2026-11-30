# apps/montecarlo — Generador de flota sintética (SPEC-20-03)

Simula N buses con movimiento estocástico alrededor de un centro (default Bogotá) y publica `telemetry.event.v1` con `source=montecarlo` e `idem_key` único por evento.

## Modos

| Modo | Flag | Destino |
|------|------|---------|
| **A** (preferido) | `--mode=go` | `POST {GO_INGEST_BASE_URL}/v1/telemetry` |
| **B** (lab) | `--mode=kafka` | Produce directo a HOT + ANALYTICS |

No requiere móvil físico. No escribe Cassandra/Postgres directo.

## Demo rápida (~30 s, 20 buses, modo A)

Prerrequisito: Compose con `go-ingest` (y workers si querés ver HOT/Postgres).

```powershell
# desde repo root
$tok = (Get-Content .env | Where-Object { $_ -match '^INGEST_TOKEN=' }) -replace '^INGEST_TOKEN=',''
cd apps/montecarlo
go run ./cmd/montecarlo `
  --mode=go `
  --buses=20 `
  --interval-ms=3000 `
  --duration-sec=30 `
  --ingest-url=http://localhost:8080 `
  --token=$tok
```

```bash
export $(grep -E '^(INGEST_TOKEN)=' ../../.env | xargs)
cd apps/montecarlo
go run ./cmd/montecarlo \
  --mode=go --buses=20 --interval-ms=3000 --duration-sec=30 \
  --ingest-url=http://localhost:8080 --token="$INGEST_TOKEN"
```

Verificar:

```powershell
curl.exe -s http://localhost:8000/v1/buses
# o CQL: SELECT bus_id, lat, lon, source FROM fleet_hot.bus_latest LIMIT 25;
```

## Flags / env

| Flag | Env | Default |
|------|-----|---------|
| `--mode` | `MC_MODE` | `go` |
| `--buses` | `MC_BUSES` | `20` |
| `--interval-ms` | `MC_INTERVAL_MS` | `3000` |
| `--duration-sec` | `MC_DURATION_SEC` | `0` (hasta Ctrl+C) |
| `--center-lat/lon` | `MC_CENTER_*` | Bogotá `4.7110,-74.0721` |
| `--radius-km` | `MC_RADIUS_KM` | `10` |
| `--stop-probability` | `MC_STOP_PROB` | `0.1` |
| `--ingest-url` | `GO_INGEST_BASE_URL` | `http://localhost:8080` |
| `--token` | `INGEST_TOKEN` | (requerido modo go) |
| `--kafka-brokers` | `KAFKA_BROKERS` | `localhost:9092` |

`idem_key` = `{bus_id}:{ts}:{nonce}` (8–128 chars).

## Compose profile `sim` (opcional)

No corre en `docker compose up` default:

```powershell
docker compose -f infra/docker/docker-compose.yml --env-file .env --profile sim up -d montecarlo
```

Variables útiles en `.env`: `MC_BUSES`, `MC_INTERVAL_MS`, `MC_DURATION_SEC` (en contenedor, `0` = forever hasta stop).

## Modo B (lab)

```powershell
go run ./cmd/montecarlo --mode=kafka --buses=10 --duration-sec=15 --kafka-brokers=localhost:9092
```

Mismo contrato JSON; salta el borde HTTP de Go (solo para lab).
