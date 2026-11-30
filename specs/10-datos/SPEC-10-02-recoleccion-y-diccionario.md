---
id: SPEC-10-02
title: Recolección, diccionario y gobernanza ligera
prd: PRD-10
status: draft
---

# SPEC-10-02 — Recolección + diccionario + gobernanza

## Objetivo

Fijar **qué se recolecta**, el **diccionario de datos** y reglas mínimas de **gobernanza** (versión, PII, retención, ownership).

## Datos recolectados (ping ~3s)

### Evento crudo (nacimiento)

| Campo | Tipo lógico | Unidad | PII | Obligatorio | Owner escritura |
|-------|-------------|--------|-----|-------------|-----------------|
| `bus_id` | string | — | No (id flota) | Sí | Go / productores |
| `ts` | string (ISO-8601 UTC) o int epoch_ms | tiempo | No | Sí | origen |
| `lat` | number | grados WGS84 | **Sí** (ubicación) | Sí | origen |
| `lon` | number | grados WGS84 | **Sí** | Sí | origen |
| `idem_key` | string | — | No | Sí | origen / Go |
| `speed_kmh` | number | km/h | No | Recomendado | origen (Monte Carlo sí) |
| `heading_deg` | number | grados 0–360 | No | No | origen |
| `source` | enum | — | No | Sí | origen |
| `route_id` | string | — | No | No (MVP) | origen |

`source` ∈ `mobile` | `montecarlo` | `k6`

### Derivados HOT (Worker A)

| Campo | Tipo | PII | Notas |
|-------|------|-----|-------|
| `updated_at` | ISO-8601 UTC | No | Última escritura Cassandra |
| `motion_status` | `moving` \| `stopped` \| `unknown` | No | Materializado |
| `stopped_since` | ISO-8601 UTC \| null | No | Para “detenido > 20 min” |

## Gobernanza MVP

| Tema | Regla |
|------|-------|
| Versionado | Contratos `*.v1`; cambios breaking → `v2` + DEC |
| Compatibilidad | En el timebox no romper `v1` sin migrar productores |
| Quién escribe stores | Solo workers tras Kafka; MCP Postgres solo lectura |
| PII | `lat`/`lon` sensibles; no pegar dumps en issues/video público sin aviso |
| Retención HOT | Estado actual indefinido mientras el bus exista; serie corta TTL ≤ 24h si se implementa |
| Retención analytics | Hechos ≥ 7 días en demo local (o volumen acotado Monte Carlo) |
| Calidad | Evento sin `bus_id`/`ts`/`lat`/`lon`/`idem_key` → rechazado en `validated` |

## Aceptación

1. **Given** el diccionario arriba, **when** se define un contrato JSON, **then** todos los campos obligatorios aparecen en el schema.
2. **Given** un campo nuevo de negocio, **when** se propone, **then** se actualiza este diccionario + versión de contrato (no “solo código”).
3. **Given** logs de demo, **when** se revisan, **then** no contienen tokens/secrets; ubicación no se imprime en masa sin necesidad.

## DoD

- [ ] Diccionario completo para MVP.
- [ ] Gobernanza referenciada en AGENTS / code-review cuando toque datos.
- [ ] Alineado a `SPEC-10-03` schemas.

## Fuera de alcance

GDPR formal, hashing irreversible, data catalog enterprise.
