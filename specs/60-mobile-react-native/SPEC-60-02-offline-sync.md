---
id: SPEC-60-02
title: Offline-first y sync en lote
prd: PRD-60
status: draft
depends_on: [SPEC-60-01]
---

# SPEC-60-02 — Offline sync

## Objetivo

Sin red (o Go 5xx): **persistir** pings y **drenar en lote** al reconectar (brief F-D2).

## Cola local

| Campo cola | Notas |
|------------|--------|
| payload JSON | Evento v1 completo (incluye `idem_key` ya asignado) |
| created_at | Orden FIFO |
| attempts | Contador de reintentos |
| status | `pending` \| `sending` \| `acked` (acked se puede borrar) |

Store MVP: **SQLite** (`expo-sqlite`) preferido. AsyncStorage solo si se documenta límite de cola y riesgo.

## Comportamiento

1. Al fallar red / timeout / 502/503: encolar el evento (no descartar).
2. 400 (schema): **no** reencolar a ciegas — log + marcar failed (bug de cliente).
3. 401: parar drain; UI pide token; no spamear.
4. Al detectar red / tras 202 reciente: drenar FIFO.
5. Sync en lote: enviar secuencial o con concurrencia baja (1–3); cada ítem sigue siendo un `POST` individual al contrato v1 (Go MVP no exige batch HTTP).
6. Tras 202: eliminar o marcar `acked`.
7. Idempotencia: **no regenerar** `idem_key` al reintentar el mismo ping (workers deduplican).

## Límites

- Cap de cola documentado (ej. 500–2000 eventos); política overflow: drop oldest + log, o stop capture — elegir una y fijarla en README.
- No bloquear UI del hilo principal con dumps masivos.

## Aceptación

1. **Given** modo avión, **when** se generan pings 15 s, **then** quedan en cola local (count > 0).
2. **Given** cola pendiente y red vuelve + Go 202, **when** sync corre, **then** cola baja a 0 y eventos llegan a la pipeline.
3. **Given** mismo `idem_key` reenviado, **when** workers procesan, **then** no corrompe HOT (idempotencia lado servidor ya especificada; cliente no cambia la key).
4. **Given** 401 en drain, **when** ocurre, **then** no vacía la cola en silencio.

## DoD

- [ ] Cola + drain demostrables (toggle offline o mock de red).
- [ ] Política de cap documentada en README mobile.

## Fuera de alcance

Conflict resolution multi-device; sync diferencial binario; WatermelonDB obligatorio.
