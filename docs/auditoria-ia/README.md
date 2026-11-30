# Auditoría de IA

Casos reales del monorepo donde se rechazó o corrigió un approach deficient de la IA (brief ≥2).

| ID | Título | Ciclo |
|----|--------|-------|
| [001](001-lat-lon-zero-value.md) | lat/lon omitidos → zero-value → 202 indebido | T-010 |
| [002](002-kafka-init-if-not-exists.md) | `rpk --if-not-exists` inexistente en v24 | infra docker |

## Plantilla

```markdown
# Caso NNN — título corto

- **Fecha:**
- **Qué sugirió la IA:**
- **Por qué era deficiente** (seguridad / escala / bordes / anti-DDD):
- **Qué se forzó** (prompt, rule, rechazo, refactor):
- **Resultado / estándar aplicado:**
- **Evidencia** (archivos / chat / DEC-006):
```
