# apps/workers

Workers Go del write-path (SPEC-30-02 / SPEC-30-03):

| Binario | Topic | Store | Consumer group |
|---------|-------|-------|----------------|
| `cmd/worker-cassandra` (Worker A) | `fleet.telemetry.hot.v1` | Cassandra HOT | `fleet-worker-a` |
| `cmd/worker-analytics` (Worker B) | `fleet.telemetry.analytics.v1` | Postgres `telemetry_facts` | `fleet-worker-b` |

Política de offset: **FetchMessage → persist OK → CommitMessages**. Si el write falla, no hay commit (retry con backoff). Payload inválido → skip + log/métrica + commit (no bloquea la partición).

## Env (alineado a `.env.example`)

Comunes:

- `KAFKA_BROKERS`
- `KAFKA_TOPIC_HOT` / `KAFKA_TOPIC_ANALYTICS`
- `WORKER_WRITE_TIMEOUT` (default `5s`)
- `WORKER_RETRY_BACKOFF` / `WORKER_MAX_RETRY_BACKOFF`

Worker A:

- `KAFKA_GROUP_WORKER_A` (default `fleet-worker-a`)
- `CASSANDRA_CONTACT_POINTS`, `CASSANDRA_PORT`, `CASSANDRA_KEYSPACE`
- `SPEED_STOPPED_THRESHOLD` (default `1.0`)
- `WORKER_HISTORY_ENABLED` (default `true` → insert en `bus_position_history`)

Worker B:

- `KAFKA_GROUP_WORKER_B` (default `fleet-worker-b`)
- `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`
- `POSTGRES_SSLMODE` (default `disable`)

## Local (Compose)

```bash
docker compose -f infra/docker/docker-compose.yml --env-file .env up -d --build \
  worker-cassandra worker-analytics go-ingest
```

Smoke E2E (tras infra healthy):

```bash
# 1) Ping vía go-ingest
curl -sS -X POST "http://localhost:8080/v1/telemetry" \
  -H "Authorization: Bearer $INGEST_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"bus_id":"BUS-W01","ts":"2026-11-30T12:00:00.000Z","lat":4.71,"lon":-74.07,"idem_key":"BUS-W01:e2e-001","speed_kmh":0.2,"source":"mobile"}'

# 2) Cassandra (Worker A)
docker exec fleet-cassandra cqlsh -e "SELECT bus_id, motion_status, last_idem_key, speed_kmh FROM fleet_hot.bus_latest_position WHERE bus_id='BUS-W01';"

# 3) Postgres (Worker B)
docker exec fleet-postgres psql -U fleet -d fleet_analytics -c "SELECT bus_id, idem_key, speed_kmh FROM telemetry_facts WHERE idem_key='BUS-W01:e2e-001';"
```

## Build local

```bash
cd apps/workers
go build -o bin/worker-cassandra ./cmd/worker-cassandra
go build -o bin/worker-analytics ./cmd/worker-analytics
```

Dockerfile targets: `worker-cassandra` | `worker-analytics`.
