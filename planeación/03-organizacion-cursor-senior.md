# Organización Cursor a nivel senior

Cómo estructurar el repo y el entorno agéntico para que un reviewer (y el video de 2 min) vean **control de contexto**, no teatro de archivos.

Investigación apoyada en docs oficiales Cursor (Rules, Skills, Hooks, AGENTS.md) y skills locales `create-rule` / `create-skill`.  
Agentes: [organización carpetas](8b9b7449-eb6b-4192-a14f-5fb570da9c06), [flujo agentico](de3fb2c7-576f-4da3-9e2c-9314e7b2eb15).

---

## Veredicto

Lo senior no es llenar `.cursor/` de artefactos. Es:

1. **`README.md` + `AGENTS.md`** claros  
2. **2–5 rules** con globs (una concern cada una)  
3. **0–2 skills** de workflow (entrega/demo)  
4. **`docs/` vivos** (arquitectura, ADRs, auditoría IA)  
5. Cero duplicación README ↔ AGENTS ↔ rules  

Legacy `.cursorrules` está deprecado: migrar a `AGENTS.md` y/o `.cursor/rules/*.mdc`.

---

## Árbol propuesto (reto ejecutivo fullstack)

```text
reto_tecnico/
├── README.md
├── AGENTS.md
├── .gitignore
├── .env.example
│
├── planeación/                      # Fase actual (humano + agente bajo @)
│   ├── transcrib.md
│   ├── 01-requerimientos-funcionales.md
│   ├── 02-abordaje-agentico-cursor.md
│   ├── 03-organizacion-cursor-senior.md
│   └── 04-preguntas-clave.md
│
├── apps/
│   ├── web/                         # Portal (React/Next)
│   ├── api/                         # Backend + agente NL
│   └── mobile/                      # Conductor offline-first
│
├── packages/
│   └── shared/                      # Contratos/eventos/tipos compartidos
│
├── infra/
│   ├── docker-compose.yml
│   ├── terraform/  (o cdk/)
│   └── k6/                          # Caos y carga
│
├── docs/
│   ├── arquitectura.md
│   ├── decisiones/                  # ADR-001-...
│   ├── auditoria-ia.md              # ≥2 casos obligatorios
│   └── checklist-entrega.md
│
├── .cursor/
│   ├── rules/
│   │   ├── architecture.mdc         # globs o alwaysApply mínimo
│   │   ├── backend.mdc              # apps/api/**, packages/**
│   │   └── frontend.mdc             # apps/web/**, apps/mobile/**
│   └── skills/
│       └── entrega-reto/
│           └── SKILL.md             # Checklist demo + video + auditoría
│
└── scripts/
    ├── smoke.sh | smoke.ps1
    └── seed.*
```

Nested `AGENTS.md` en `apps/api` o `apps/web` solo si las convenciones se densifican.

---

## Rules vs Skills vs Commands vs Hooks

| Mecanismo | Activación | Usar para | Evitar |
|-----------|------------|-----------|--------|
| **AGENTS.md / Rules** | Siempre / glob / smart | Invariantes, límites de capas, “nunca hagas X” | Style guides enormes |
| **Skills** | On-demand / relevancia | Playbooks (entrega, demo, auditoría) | Normas que deben valer siempre |
| **Commands** | Slash manual | Opcional; preferir skills | Duplicar skills |
| **Hooks** | Lifecycle | Enforcement real (secretos, format) | Moda; omitir en la mayoría del reto |

Regla práctica: empezar con README + AGENTS; añadir rule solo cuando el agente **repite el mismo error ≥2 veces**.

---

## Qué poner en cada sitio

| Contenido | Dónde |
|-----------|--------|
| Cómo clonar/correr | `README.md` |
| Mapa repo, comandos, no-negociables del agente | `AGENTS.md` |
| Convenciones por capa | `.cursor/rules/*.mdc` con globs |
| Playbook de cierre / video | `.cursor/skills/entrega-reto/` |
| ADRs, arquitectura, auditoría | `docs/` |
| Brief y priorización pre-código | `planeación/` |

Principio: root = contrato humano+agente; `.cursor` = comportamiento escopado; `docs` = conocimiento durable citado con `@`, no duplicado.

---

## Contenido tipico de AGENTS.md (esqueleto)

- Mapa de carpetas (pocas líneas)  
- Stack elegido + boundaries (dominio sin frameworks)  
- Cómo correr / test / smoke  
- No-negociables: no secrets; no saltarse capas; documentar desviaciones de la IA  
- “Antes de cambiar X, lee `docs/arquitectura.md` y ADRs”

---

## Señales que ve un reviewer senior

**Positivas:** setup reproducible; pocas rules accionables; ADRs cortos; separación apps/infra/docs; auditoría IA concreta; commits narrativos; `.env.example` limpio.

**Teatro / red flags:** 15 rules always-on; docs que contradicen el código; `.cursor` más grande que `apps/`; skills que reexplican TypeScript básico; dump de commits únicos.

---

## Checklist antes de grabar los 2 min de “entorno agéntico”

- [ ] Mostrar `AGENTS.md` y explicar el contrato  
- [ ] Abrir 1–2 rules `.mdc` y decir por qué existen (error real que previenen)  
- [ ] Mostrar skill o prompt de entrega / auditoría  
- [ ] Enseñar un ejemplo de `@docs` + Plan Mode o chat con DoD  
- [ ] Contar 1 caso de “la IA propuso X; yo forcé Y” en vivo  

---

## Anti-patrones a evitar en este reto

1. Copiar el stack completo del brief sin justificación  
2. Microservicios de verdad cuando un modular monolith + bus basta para 12 h  
3. Duplicar el PDF entero dentro de rules  
4. Commands + skills equivalentes  
5. Hooks por moda en Windows sin necesidad  
6. Planeación novelística sin criterios de aceptación verificables  

---

## Fuentes

- [Cursor Rules](https://cursor.com/docs/rules)  
- [Agent Skills](https://cursor.com/docs/skills)  
- [Customize Cursor](https://cursor.com/docs/customize-cursor)  
- [Hooks](https://cursor.com/docs/hooks)  
- Skills locales: `create-rule`, `create-skill`
