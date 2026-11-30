---
name: code-review
description: >-
  Hace code review estructurado (PASS/FAIL) de un diff, PR o paths dados,
  alineado a DEC-001, safe-codegen y code-review-gate. Usar al revisar trabajo
  de otro agente, un slice cerrado, o antes de merge/demo.
disable-model-invocation: true
---

# Code review

## Relación con la rule

La rule `code-review-gate.mdc` es el **checklist corto** en implementación.  
Esta skill es el **playbook de review** (informe humano/agente).

## Pasos

1. Acotar scope: paths, PR, o salida de `ejecutar-spec`.
2. Leer PRD/spec relacionados si existen.
3. Evaluar PASS/FAIL:
   - Bordes (Go escritura / FastAPI lectura / UI sin infra)
   - Spec/DoD y scope creep
   - Datos (idempotencia, última pos `bus_id`)
   - Seguridad (`safe-codegen`: eval, secrets, inyección)
   - Errores y observabilidad mínima
   - Tests/verificación
   - Legibilidad (invitar `codigo-limpio` si FAIL suave)
4. Listar hallazgos: crítico / mayor / menor + archivo:línea si aplica.
5. Proponer fixes mínimos (o invocar skill `codigo-limpio` / re-`ejecutar-spec`).
6. Veredicto: **APPROVE** / **REQUEST CHANGES**.

## No hacer

- No reimplementar features nuevas en la review.
- No nitpicks de estilo sin impacto si el linter no existe aún.
