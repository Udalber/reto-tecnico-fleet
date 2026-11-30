# Auditoría de IA

Casos donde se rechazó o corrigió un approach del IDE agéntico (brief ≥2; los **003** y **004** son los de entrega).

| ID | Título | Enfoque |
|----|--------|---------|
| [003](003-un-prd-vs-multi-prd-datos-primero.md) | Un PRD / Go al centro → multi-PRD + datos primero | Scope / SDD |
| [004](004-un-topic-fastapi-vs-dos-topics-go.md) | Un topic + FastAPI ingest → 2 topics + Go + borde lectura + Monte Carlo | Arquitectura |
| [001](001-lat-lon-zero-value.md) | lat/lon omitidos → zero-value → 202 indebido | Código Go (extra) |
| [002](002-kafka-init-if-not-exists.md) | `rpk --if-not-exists` inexistente en v24 | Infra (extra) |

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
