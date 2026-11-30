---
name: ejecutar-spec
description: >-
  Ejecuta una spec SDD del monorepo (cualquier lenguaje/capa: Go, Python,
  React, RN, infra). Lee bitácora, PRD y spec, implementa solo el DoD, verifica
  y aplica code-review-gate. Usar cuando haya un ítem doing o una SPEC-*.md.
---

# Ejecutar spec (agnóstica al lenguaje)

## Alcance

**No** está orientada a un solo lenguaje. El stack del path lo dictan la spec y DEC-001:

| Spec en… | Suele tocar |
|----------|-------------|
| `30-go-ingest` / workers | Go |
| `40-api-fastapi` | Python / FastAPI / LangChain |
| `50-web-react` | React / TS |
| `60-mobile` | React Native |
| `10-datos` / `20-kafka` | CQL, SQL, contratos, a veces varios langs |

## Pasos

1. Confirmar ítem en `.cursor/decisiones/BITACORA.html` en `doing` (si no, pedir al humano).
2. Leer PRD padre y la `SPEC-*.md`.
3. Leer DEC-001 y rules del path (architecture, go-writepath, ui-clients, etc.).
4. Implementar **solo** el DoD. Sin gold-plating ni otro PRD.
5. Verificar con el comando de la spec (o indicar que aún no existe).
6. Aplicar `.cursor/rules/code-review-gate.mdc` (PASS/FAIL).
7. Reportar: archivos | cómo probar | riesgos | ¿hubo refactor anti-IA? → `docs/auditoria-ia/`.

## No hacer

- No asumir “todo en Python” o “todo en Go”.
- No MSK/Druid/Keyspaces para “probar en serio”.
- No marcar bitácora `done` sin OK humano.
