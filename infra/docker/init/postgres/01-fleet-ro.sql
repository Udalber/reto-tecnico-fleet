-- Role de solo lectura (MCP / consumers). Alineado a FLEET_PG_READONLY_URL en .env.example.
-- Sin tablas de negocio aún (ola 1 = SPEC-10-*). Este script solo deja el stub SELECT-ready.

DO $$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'fleet_ro') THEN
    CREATE ROLE fleet_ro LOGIN PASSWORD 'fleet_ro';
  END IF;
END
$$;

GRANT CONNECT ON DATABASE fleet_analytics TO fleet_ro;
GRANT USAGE ON SCHEMA public TO fleet_ro;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO fleet_ro;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO fleet_ro;
