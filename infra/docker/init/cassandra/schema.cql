-- SPEC-10-04 — Cassandra HOT (Compose local, RF=1)
-- Aplicado por el job one-shot cassandra-init (cqlsh -f).

CREATE KEYSPACE IF NOT EXISTS fleet_hot
WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};

CREATE TABLE IF NOT EXISTS fleet_hot.bus_latest_position (
  bus_id text PRIMARY KEY,
  lat double,
  lon double,
  speed_kmh double,
  heading_deg double,
  ts timestamp,
  updated_at timestamp,
  motion_status text,
  stopped_since timestamp,
  route_id text,
  source text,
  last_idem_key text
);

CREATE TABLE IF NOT EXISTS fleet_hot.bus_position_history (
  bus_id text,
  ts timestamp,
  lat double,
  lon double,
  speed_kmh double,
  idem_key text,
  PRIMARY KEY (bus_id, ts)
) WITH CLUSTERING ORDER BY (ts DESC)
  AND default_time_to_live = 86400;
