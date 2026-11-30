/**
 * SPEC-20-04 — carga/caos contra Go ingest local (Compose).
 * ~10% duplicados (misma idem_key), ~5% errores (payload inválido / sin auth),
 * resto válidos source=k6.
 *
 * Env: BASE_URL, INGEST_TOKEN, VUS, DURATION, BUSES
 * Prohibido: MSK / APIs cloud de pago.
 */
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';
import { randomIntBetween, randomItem } from 'https://jslib.k6.io/k6-utils/1.4.0/index.js';

const BASE_URL = (__ENV.BASE_URL || 'http://localhost:8080').replace(/\/$/, '');
const TOKEN = __ENV.INGEST_TOKEN || '';
const BUSES = Math.max(1, parseInt(__ENV.BUSES || '100', 10));
const VUS = Math.max(1, parseInt(__ENV.VUS || '5', 10));
const DURATION = __ENV.DURATION || '30s';
/** Pausa entre iters (ms). Default 100 evita saturar rate-limit local en smoke. */
const THINK_MS = Math.max(0, parseInt(__ENV.THINK_MS || '100', 10));

const dupSent = new Counter('k6_dup_requests');
const errSent = new Counter('k6_error_requests');
const okSent = new Counter('k6_ok_requests');
const expected4xxOk = new Rate('k6_expected_4xx_ok');
const expected202Ok = new Rate('k6_expected_202_ok');
const ingestLatency = new Trend('k6_ingest_latency', true);

export const options = {
  vus: VUS,
  duration: DURATION,
  thresholds: {
    // Holgados MVP (SPEC-20-04). Subir THINK_MS / bajar VUS si fallan bajo rate-limit.
    http_req_duration: ['p(95)<3000'],
    k6_expected_202_ok: ['rate>0.85'],
    k6_expected_4xx_ok: ['rate>0.80'],
  },
};

/** Pool por VU: claves recientes para reinyectar duplicados. */
const recentKeys = [];

function busId() {
  const n = randomIntBetween(1, BUSES);
  return `K6-${String(n).padStart(3, '0')}`;
}

function newIdemKey(bus) {
  return `${bus}-${Date.now()}-${randomIntBetween(1000, 9999)}-${__VU}`;
}

function validBody(bus, idemKey) {
  const lat = 4.71 + (Math.random() - 0.5) * 0.08;
  const lon = -74.07 + (Math.random() - 0.5) * 0.08;
  return JSON.stringify({
    bus_id: bus,
    ts: new Date().toISOString(),
    lat: lat,
    lon: lon,
    idem_key: idemKey,
    speed_kmh: randomIntBetween(0, 60),
    heading_deg: randomIntBetween(0, 359),
    source: 'k6',
  });
}

function authHeaders() {
  return {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${TOKEN}`,
  };
}

function postTelemetry(body, headers) {
  const res = http.post(`${BASE_URL}/v1/telemetry`, body, {
    headers: headers,
    tags: { endpoint: 'telemetry' },
  });
  ingestLatency.add(res.timings.duration);
  return res;
}

/**
 * Escenario por request:
 *  r < 0.05  → error intencional (~5%)
 *  r < 0.15  → duplicado (~10%)
 *  else      → válido nuevo (~85%)
 */
export default function () {
  if (!TOKEN) {
    throw new Error('INGEST_TOKEN env is required (never hardcode; pass from .env)');
  }

  const r = Math.random();
  const bus = busId();

  if (r < 0.05) {
    errSent.add(1);
    // Alternar: payload inválido (con auth) vs sin auth (payload ok).
    if (Math.random() < 0.5) {
      const bad = JSON.stringify({
        bus_id: bus,
        ts: 'not-a-timestamp',
        lat: 999,
        lon: -74.07,
        idem_key: 'short',
        source: 'k6',
      });
      const res = postTelemetry(bad, authHeaders());
      const ok = check(res, {
        'error path: 4xx validation': (x) => x.status >= 400 && x.status < 500,
      });
      expected4xxOk.add(ok);
    } else {
      const idem = newIdemKey(bus);
      const res = postTelemetry(validBody(bus, idem), {
        'Content-Type': 'application/json',
        // sin Authorization / X-API-Key
      });
      const ok = check(res, {
        'error path: 401/403 no auth': (x) => x.status === 401 || x.status === 403,
      });
      expected4xxOk.add(ok);
    }
    if (THINK_MS > 0) {
      sleep(THINK_MS / 1000);
    }
    return;
  }

  if (r < 0.15 && recentKeys.length > 0) {
    dupSent.add(1);
    const prev = randomItem(recentKeys);
    const res = postTelemetry(validBody(prev.bus, prev.idem), authHeaders());
    const ok = check(res, {
      'dup path: 202 accepted': (x) => x.status === 202,
    });
    expected202Ok.add(ok);
    if (THINK_MS > 0) {
      sleep(THINK_MS / 1000);
    }
    return;
  }

  okSent.add(1);
  const idem = newIdemKey(bus);
  recentKeys.push({ bus: bus, idem: idem });
  if (recentKeys.length > 40) {
    recentKeys.shift();
  }
  const res = postTelemetry(validBody(bus, idem), authHeaders());
  const ok = check(res, {
    'ok path: 202 accepted': (x) => x.status === 202,
  });
  expected202Ok.add(ok);

  if (THINK_MS > 0) {
    sleep(THINK_MS / 1000);
  }
}

export function setup() {
  const health = http.get(`${BASE_URL}/healthz`);
  if (health.status !== 200) {
    throw new Error(`go-ingest healthz failed status=${health.status} url=${BASE_URL}`);
  }
  return { base: BASE_URL, buses: BUSES, vus: VUS, duration: DURATION };
}

export function handleSummary(data) {
  const rate202 = data.metrics.k6_expected_202_ok
    ? (data.metrics.k6_expected_202_ok.values.rate * 100).toFixed(1) + '%'
    : 'n/a';
  const rate4xx = data.metrics.k6_expected_4xx_ok
    ? (data.metrics.k6_expected_4xx_ok.values.rate * 100).toFixed(1) + '%'
    : 'n/a';
  const lines = [
    '# k6 smoke summary (SPEC-20-04)',
    '',
    `- BASE_URL: ${BASE_URL}`,
    `- VUS: ${VUS}`,
    `- DURATION: ${DURATION}`,
    `- BUSES: ${BUSES}`,
    `- THINK_MS: ${THINK_MS}`,
    `- http_reqs: ${data.metrics.http_reqs ? data.metrics.http_reqs.values.count : 'n/a'}`,
    `- http_req_duration p95: ${
      data.metrics.http_req_duration
        ? data.metrics.http_req_duration.values['p(95)'].toFixed(2) + ' ms'
        : 'n/a'
    }`,
    `- k6_ok_requests: ${metricCount(data, 'k6_ok_requests')}`,
    `- k6_dup_requests: ${metricCount(data, 'k6_dup_requests')}`,
    `- k6_error_requests: ${metricCount(data, 'k6_error_requests')}`,
    `- k6_expected_202_ok: ${rate202}`,
    `- k6_expected_4xx_ok: ${rate4xx}`,
    `- thresholds: exit 0 = PASS`,
    '',
    'Post-check manual (Compose): distinct bus_id en Cassandra ≈ buses válidos;',
    'telemetry_facts sin filas duplicadas por idem_key.',
    '',
  ];
  const text = lines.join('\n');
  // CWD en imagen grafana/k6 = /; el volume monta este dir en /scripts.
  return {
    stdout: text,
    '/scripts/results/last-smoke.txt': text,
  };
}

function metricCount(data, name) {
  const m = data.metrics[name];
  if (!m || !m.values) return '0';
  return String(m.values.count != null ? m.values.count : m.values.value || 0);
}
