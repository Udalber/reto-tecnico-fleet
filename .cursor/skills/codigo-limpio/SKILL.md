---
name: codigo-limpio
description: >-
  Aplica un playbook de código limpio al diff o módulo actual (nombres,
  funciones cortas, capas, sin dead code). Usar al refactorizar, tras
  generar código con IA, o cuando el humano pida limpiar un archivo/PR.
disable-model-invocation: true
---

# Código limpio

## Cuándo

Tras un `ejecutar-spec`, antes de code-review, o sobre un path concreto (`@archivo`).

## Playbook

1. Leer el código tocado y la rule de arquitectura del path.
2. Checklist:
   - Nombres que revelan intención; sin abreviaturas opacas.
   - Funciones/métodos con una responsabilidad; preferir < ~40 líneas salvo justificación.
   - Sin dead code, comentarios obsoletos, ni `console.log`/`print` de debug.
   - Dominio sin imports de infra (Kafka, DB, HTTP frameworks).
   - Duplicación: extraer solo si hay 2+ usos reales.
   - Errores visibles; no swallow.
3. Aplicar refactors **mínimos** (no reescribir el módulo entero).
4. Re-correr verificación de la spec si existe.
5. Resumen: qué se limpió / qué se dejó a propósito.

## No hacer

- No cambiar bordes de arquitectura “de paso”.
- No reformatear el repo completo.
- No añadir abstracciones “por si acaso”.
