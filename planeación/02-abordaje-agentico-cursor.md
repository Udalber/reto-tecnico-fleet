# Abordaje agéntico con Cursor

Cómo orquestar este reto como arquitecto senior: la IA es **exoesqueleto**, no muleta.  
Basado en docs Cursor (Plan Mode, Agent, Rules, Subagents) e investigación de flujo para deadline 8–12 h.

---

## Principio rector

> **Plan Mode decide el sistema; Agent Mode lo construye por slices; subagentes investigan en paralelo; la serialización protege contratos; el evaluador compra juicio documentado, no velocidad bruta.**

El brief evalúa explícitamente: auditoría de IA, entorno agéntico (2 min en video), Clean Architecture. El “cómo trabajas con Cursor” es parte del producto entregable.

---

## Fases (mapa de 8–12 h)

| Fase | % tiempo | Modo Cursor | Salida |
|------|----------|-------------|--------|
| Discovery | 10–15% | Ask / lectura | Requisitos capas + ambigüedades + MVP |
| Plan | 15–20% | **Plan Mode** | Arquitectura, ADRs, slice vertical, out-of-scope |
| Scaffold entorno agéntico | 5–10% | Agent acotado | `AGENTS.md`, 2–3 rules, skeleton monorepo, compose mínimo |
| Implement por slices | 40–45% | Agent (+ subagentes) | Slice E2E primero, luego capas |
| Review / auditoría IA | 10% | Agent + juicio humano | ≥2 casos de refactor forzado documentados |
| Deliver | 5–10% | Agent ligero | README, video script, checklist |

Regla dura: **no abrir Agent Mode de features hasta cerrar Discovery + Plan + contratos**.

---

## Flujo operativo recomendado

### 1. Discovery (esta carpeta `planeación/`)

- Transcribir brief → capas funcionales  
- Separar: lo que miden vs lo que piden vs lo que es libre  
- Definir el **único flujo que debe impresionar** en demo

### 2. Plan Mode (antes de código de producto)

Prompt tipo:

```text
Goal: MVP Portal Monitoreo de Flotas (telemetría + agente NL + web + móvil offline)
Constraints: 8–12h; Clean Architecture; stack libre pero justificado; mocks OK si se documentan
Entregar: plan con slice vertical #1, ADRs, out-of-scope, orden de implementación, riesgos
No implementar aún.
```

Guardar el plan en workspace (`docs/` o `planeación/plan-tecnico.md`) para versionarlo y `@` citarlo.

### 3. Scaffold (un solo chat Agent, acotado)

- Monorepo `apps/` + `packages/` + `infra/` + `docs/`  
- Health endpoints, `.env.example`, scripts `dev/test/lint`  
- Docker Compose mínimo (o documentado qué se mockea)  
- **Sin features de negocio todavía**

### 4. Implementación por slices (chats cortos)

Orden sugerido (alineado a `01-requerimientos-funcionales.md` capa 6):

1. Dominio + contrato de evento de telemetría  
2. Producer → bus → consumer → store  
3. API lectura + WS/SSE  
4. Web: mapa + alertas  
5. Agente NL + chat  
6. Móvil offline + sync  
7. k6 + IaC + CI móvil  
8. Auditoría + README + guion video

Plantilla de prompt por slice:

```text
Contexto: @planeación/plan-tecnico.md @docs/adr/...
Objetivo: [slice concreto]
Constraints: Clean Architecture; dependencias hacia adentro; tests del happy path
Definition of done: [checklist]
No tocar: [módulos]
Verifica con: [comando]
```

### 5. Review + Auditoría de IA (obligatorio del brief)

Durante el trabajo, **capturar en vivo** (≥2):

| Campo | Contenido |
|-------|-----------|
| Qué sugirió la IA | Enfoque X |
| Por qué era deficiente | Seguridad / escala / acoplamiento / anti-DDD |
| Qué forzó el humano | Prompt de refactor / rule / rechazo |
| Resultado | Estándar internacional aplicado |

Esto alimenta README y los 2 minutos del video.

### 6. Deliver

- README ejecutivo (setup <5 min o “modo demo con mocks”)  
- Video: arquitectura → demo → entorno agéntico  
- Repo público + commits narrativos

---

## Plan vs Agent vs Subagentes

| Situación | Usar |
|-----------|------|
| Arquitectura, tradeoffs, contratos | Plan Mode |
| Feature acotada con DoD claro | Agent Mode |
| “¿Dónde está X / cómo está Y?” | Ask o explore |
| Research FE y BE en paralelo (sin mismos archivos) | Subagentes en paralelo |
| Scaffold, schema, auth, migraciones | **Serial** (nunca paralelo) |
| Review final / README / narrativa | Una sola voz (serial) |

**Heurística:** paralelizá investigación; serializá contratos y scaffold.

---

## Documentación viva (mínima, senior)

| Artefacto | Rol |
|-----------|-----|
| Spec funcional | `01-requerimientos-funcionales.md` (qué / aceptación) |
| Plan técnico | Cómo a alto nivel + slice + riesgos |
| ADR ligeros | Una decisión por archivo (stack bus, DB, monorepo, mocks) |
| Auditoría IA | Sección README + log en `docs/auditoria-ia.md` |
| AGENTS.md / rules | Contrato del agente (ver `03-organizacion-cursor-senior.md`) |

---

## Estrategia anti-muleta (señales de seniority)

1. Rules cortas y accionables; no essays always-on  
2. Rechazar/refactorizar output mediocre (y documentarlo)  
3. Un slice E2E completo > cinco módulos a medias  
4. Justificar Kafka vs RabbitMQ/Redpanda, Timescale vs Postgres+hypertables, etc.  
5. Si no cabe Kafka real: mock/free tier **con criterio ejecutivo escrito**  
6. Commits que cuenten historia (scaffold → domain → ingest → ui → agent → chaos)

---

## Riesgos del proceso agéntico

| Riesgo | Mitigación |
|--------|------------|
| Over-scope por “la IA puede más” | Congelar scope a mitad del timebox |
| Código sin límites de capas | Rule de arquitectura + review humano |
| Paralelizar demasiado | Solo explore en paralelo |
| Olvidar auditoría IA | Plantilla lista desde el día 1 |
| Demo frágil | Seed data + script smoke + modo mock documentado |
| Video sin “entorno agéntico” | Grabar 2 min de `.cursor/`, AGENTS.md, prompts reales |
