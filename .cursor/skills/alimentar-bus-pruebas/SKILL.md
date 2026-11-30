---
name: alimentar-bus-pruebas
description: >-
  Playbook para alimentar Kafka (topics HOT y ANALYTICS) con datos de prueba:
  Monte Carlo, scripts o productor de carga, respetando el contrato del evento.
  Usar al probar workers, mapa, agente o antes de k6/demo.
disable-model-invocation: true
---

# Alimentar el bus de datos (pruebas)

## Objetivo

Meter telemetría realista en Kafka **sin** depender solo del móvil, para ejercitar Worker A/B, Cassandra, Postgres, FastAPI y el mapa.

## Antes

- Contrato de mensaje (`PRD/20`, specs): `bus_id`, lat, lon, ts, `idem_key`, …
- Topics HOT + ANALYTICS (nombres en compose/spec).
- Preferencia: publicar vía **Go ingest** (mismo borde que prod) o productor de prueba documentado.

## Playbook

1. Confirmar Compose up (Kafka healthy) — si no, skill `levantar-compose-demo`.
2. Elegir modo:
   - **Monte Carlo:** flota sintética (trayectorias, paradas, ruido) → Go o producer.
   - **Script puntual:** N buses × M puntos (fixture reproducible).
   - **Carga:** derivar a `correr-k6-local` (dup ~10%, error ~5%).
3. Incluir `idem_key` estable cuando se pruebe dedup.
4. Verificar fan-out: mensajes en ambos topics (o documentar si el test es solo HOT).
5. Comprobar efecto: Cassandra última pos / Postgres hecho / API snapshot.
6. Documentar comando exacto en README o `scripts/` para repetir la demo.

## No hacer

- Escribir Cassandra/Postgres directo “para ir más rápido” (salta el bus).
- Inventar schema distinto al contrato.
- Apuntar a MSK cloud para pruebas locales.
