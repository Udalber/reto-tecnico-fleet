---
name: entrega-reto
description: >-
  Checklist de cierre del reto (README, auditoría IA ≥2, compose, k6, video,
  IaC). Usar al preparar entrega o sustentación. Puede delegar a skills
  levantar-compose-demo, correr-k6-local, code-review.
disable-model-invocation: true
---

# Entrega del reto

## Checklist

- [ ] README raíz: demo URLs + smoke-e2e + montecarlo + k6 + video notes
- [ ] ≥2 casos en `docs/auditoria-ia/` (`001-*.md`, `002-*.md`, …)
- [ ] Bitácora + LOG + DEC-006 coherentes
- [ ] Compose: `infra/docker/docker-compose.yml` + skill `levantar-compose-demo`
- [ ] Smoke E2E: `scripts/smoke-e2e.ps1` / `scripts/smoke-e2e.sh`
- [ ] Monte Carlo: `apps/montecarlo` (Compose profile `sim` o `go run`)
- [ ] k6: `infra/k6/telemetry-chaos.js` + skill `correr-k6-local` (solo Compose)
- [ ] Terraform stub: `infra/terraform/` (sin apply de pago)
- [ ] Guion video (2 min entorno agéntico): DEC-002 + DEC-006 + rules/skills
      — pointer: sección «Video / sustentación» en README raíz

## Paths reales (no inventar)

| Tema | Path |
|------|------|
| Compose | `infra/docker/` |
| k6 | `infra/k6/telemetry-chaos.js` |
| Terraform | `infra/terraform/` |
| Smoke | `scripts/smoke-e2e.ps1` · `.sh` |
| Monte Carlo | `apps/montecarlo/` |
| Auditoría IA | `docs/auditoria-ia/` |
| Arquitectura | `.cursor/decisiones/DEC-001-arquitectura-stack-runtime.html` |
| Entorno agéntico | `.cursor/decisiones/DEC-002-entorno-trabajo-agentico.html` |
| Ciclos | `.cursor/decisiones/DEC-006-ciclos-agentes.html` |

## Salida

Gaps honestos vs `PRD/00` Scope OUT. No marcar bitácora `done` sin OK humano. No LangChain sin API key.
