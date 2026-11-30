#!/usr/bin/env bash
# Smoke E2E write-path: go-ingest health → POST telemetry → Cassandra + Postgres.
# Lee INGEST_TOKEN de .env sin echo. Exit 0 OK / nonzero FAIL.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ROOT}/.env"
INGEST_BASE="${GO_INGEST_BASE_URL:-http://localhost:8080}"
INGEST_BASE="${INGEST_BASE%/}"
PG_USER="${POSTGRES_USER:-fleet}"
PG_DB="${POSTGRES_DB:-fleet_analytics}"
WAIT_SEC="${SMOKE_WAIT_SEC:-8}"
RETRIES="${SMOKE_RETRIES:-6}"

die() { echo "FAIL $*" >&2; exit 1; }
ok() { echo "OK  $*"; }
step() { echo "==> $*"; }

[[ -f "$ENV_FILE" ]] || die ".env no existe en $ROOT"

# shellcheck disable=SC1090
INGEST_TOKEN="$(grep -E '^\s*INGEST_TOKEN\s*=' "$ENV_FILE" | head -n1 | sed -E 's/^\s*INGEST_TOKEN\s*=\s*//; s/^"//; s/"$//')"
[[ -n "${INGEST_TOKEN}" ]] || die "INGEST_TOKEN vacío o ausente en .env"

STAMP="$(date -u +%Y%m%d%H%M%S)"
BUS_ID="BUS-SMOKE-${STAMP}"
IDEM_KEY="${BUS_ID}:smoke-${STAMP}"
TS="$(date -u +%Y-%m-%dT%H:%M:%S.000Z)"

step "1/4 Health go-ingest"
code="$(curl -sS -o /dev/null -w '%{http_code}' "${INGEST_BASE}/healthz" || true)"
[[ "$code" == "200" ]] || die "healthz HTTP $code"
ok "go-ingest healthy"

step "2/4 POST /v1/telemetry (bus_id=${BUS_ID})"
code="$(curl -sS -o /dev/null -w '%{http_code}' -X POST "${INGEST_BASE}/v1/telemetry" \
  -H "Authorization: Bearer ${INGEST_TOKEN}" \
  -H "Content-Type: application/json" \
  -d "{\"bus_id\":\"${BUS_ID}\",\"ts\":\"${TS}\",\"lat\":4.711,\"lon\":-74.0721,\"idem_key\":\"${IDEM_KEY}\",\"speed_kmh\":12.5,\"source\":\"k6\"}" \
  || true)"
[[ "$code" == "202" ]] || die "telemetry HTTP $code"
ok "telemetry accepted (202)"

step "3/4 Esperar workers (${WAIT_SEC}s + reintentos)"
sleep "$WAIT_SEC"

cass_ok=0
pg_ok=0
for i in $(seq 1 "$RETRIES"); do
  echo "    intento ${i}/${RETRIES}…"
  if [[ "$cass_ok" -eq 0 ]]; then
    out="$(docker exec fleet-cassandra cqlsh -e "SELECT bus_id, last_idem_key FROM fleet_hot.bus_latest_position WHERE bus_id='${BUS_ID}';" 2>&1 || true)"
    if echo "$out" | grep -q "${BUS_ID}" && echo "$out" | grep -q "${IDEM_KEY}"; then
      cass_ok=1
      ok "Cassandra fila bus_id + last_idem_key"
    fi
  fi
  if [[ "$pg_ok" -eq 0 ]]; then
    out="$(docker exec fleet-postgres psql -U "$PG_USER" -d "$PG_DB" -tAc "SELECT bus_id FROM telemetry_facts WHERE idem_key='${IDEM_KEY}';" 2>&1 || true)"
    if echo "$out" | grep -q "${BUS_ID}"; then
      pg_ok=1
      ok "Postgres fila idem_key"
    fi
  fi
  [[ "$cass_ok" -eq 1 && "$pg_ok" -eq 1 ]] && break
  sleep 3
done

step "4/4 Resultado"
[[ "$cass_ok" -eq 1 ]] || die "sin fila Cassandra para ${BUS_ID}"
[[ "$pg_ok" -eq 1 ]] || die "sin fila Postgres para ${IDEM_KEY}"
ok "smoke E2E PASS (bus_id=${BUS_ID})"
exit 0
