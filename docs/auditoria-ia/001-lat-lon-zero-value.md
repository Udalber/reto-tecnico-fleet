# Caso 001 — lat/lon omitidos → zero-value (T-010)

- **Fecha:** 2026-11-29 / ciclo T-010 (Ola 2a)
- **Qué sugirió la IA:** modelar `lat`/`lon` como `float64` en el contrato Go `telemetry.event.v1` y validar rangos numéricos.
- **Por qué era deficiente:** en Go, omitir el campo JSON deja `0.0` (zero-value). Un ping sin coordenadas pasaba validación de rango y el gateway respondía **202**, contaminando HOT/analítico con (0,0).
- **Qué se forzó:** review FAIL (`REQUEST CHANGES`); fix a `*float64` + check `nil` → **400** si faltan. Reglas: validación explícita de presencia vs valor.
- **Resultado / estándar aplicado:** contrato con pointers para required numéricos; tester confirmó 400 en omitidos. Evidencia en DEC-006 ciclo T-010.
- **Evidencia:** `apps/go-ingest/internal/domain/event.go` · `.cursor/decisiones/DEC-006-ciclos-agentes.html` (#c-t010)
