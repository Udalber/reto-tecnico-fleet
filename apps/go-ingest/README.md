# apps/go-ingest

Borde HTTP de **escritura** de telemetría (SPEC-30-01 / SPEC-30-05 / SPEC-20-02).

Auth → validar `telemetry.event.v1` → produce fan-out a:

- `fleet.telemetry.hot.v1`
- `fleet.telemetry.analytics.v1`

Partition key = `bus_id`. **No** escribe Cassandra ni Postgres.

## Endpoints

| Método | Path | Notas |
|--------|------|--------|
| `POST` | `/v1/telemetry` | Bearer o `X-API-Key` = `INGEST_TOKEN` → 202 si ambos produces OK |
| `GET` | `/healthz` | liveness |

## Variables de entorno

Ver `.env.example` en la raíz del monorepo:

| Var | Default | Rol |
|-----|---------|-----|
| `GO_INGEST_ADDR` | `0.0.0.0:8080` | bind HTTP |
| `INGEST_TOKEN` | (requerido) | auth |
| `KAFKA_BROKERS` | `localhost:9092` | brokers (Compose interno: `kafka:9092`) |
| `KAFKA_TOPIC_HOT` | `fleet.telemetry.hot.v1` | topic HOT |
| `KAFKA_TOPIC_ANALYTICS` | `fleet.telemetry.analytics.v1` | topic analytics |
| `MAX_BODY_BYTES` | `32768` | límite body |
| `RATE_LIMIT_RPS` | `100` | techo demo / k6 |
| `RATE_LIMIT_BURST` | `20` | burst |
| `KAFKA_PRODUCE_TIMEOUT` | `5s` | timeout produce |

## Correr local (binario)

Prerrequisito: Kafka/Redpanda up (`infra/docker`).

```powershell
# desde apps/go-ingest
$env:INGEST_TOKEN = (Get-Content ../../.env | Where-Object { $_ -match '^INGEST_TOKEN=' }) -replace '^INGEST_TOKEN=',''
$env:KAFKA_BROKERS = "localhost:9092"
$env:GO_INGEST_ADDR = "0.0.0.0:8080"
go run ./cmd/ingest
```

```bash
export $(grep -E '^(INGEST_TOKEN|KAFKA_)' ../../.env | xargs)
export GO_INGEST_ADDR=0.0.0.0:8080
go run ./cmd/ingest
```

## Curl de prueba

```powershell
curl.exe -s -i -X POST http://localhost:8080/v1/telemetry `
  -H "Authorization: Bearer $env:INGEST_TOKEN" `
  -H "Content-Type: application/json" `
  -d "{\"bus_id\":\"BUS-042\",\"ts\":\"2026-11-30T05:00:00Z\",\"lat\":-12.0464,\"lon\":-77.0428,\"idem_key\":\"demo-key-0001\",\"source\":\"k6\"}"
```

Esperado: `HTTP/1.1 202 Accepted`.

Verificar topics:

```powershell
docker exec fleet-kafka rpk topic consume fleet.telemetry.hot.v1 -n 1 -X brokers=localhost:9092
docker exec fleet-kafka rpk topic consume fleet.telemetry.analytics.v1 -n 1 -X brokers=localhost:9092
```

## Compose

```powershell
docker compose -f infra/docker/docker-compose.yml --env-file .env up -d --build go-ingest
```

Puerto host: `8080` (`GO_INGEST_HOST_PORT`).

## Layout

```text
cmd/ingest/main.go
internal/config/
internal/domain/     # sin imports Kafka/HTTP
internal/httpapi/
internal/kafka/
```

TLS: en prod termina en reverse proxy; local Compose usa HTTP.
