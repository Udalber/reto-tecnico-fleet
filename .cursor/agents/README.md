# `.cursor/agents` — Custom subagents

Definiciones Cursor (markdown + YAML). Ver **DEC-005**.

| Agente | Archivo | Rol | Readonly |
|--------|---------|-----|----------|
| `implementer` | `implementer.md` | Una SPEC → DoD | no |
| `reviewer` | `reviewer.md` | PASS/FAIL independiente | **sí** |
| `tester` | `tester.md` | Smoke/evidencia post-APPROVE | no |
| `architect` | `architect.md` | DEC/LOG/specs; no apps | no |
| `auditor-ia` | `auditor-ia.md` | Casos anti-IA en `docs/auditoria-ia/` | no |

## Ciclo

`implementer` → `reviewer` → (fix ≤2) → `tester` → (fix ≤1) → **humano GO** → bitácora `done`

## Uso

En Agent chat (padre), pedí delegación explícita o dejá que el Agent elija por `description`.

Plantilla: ver DEC-005 §4.

## Skills relacionadas

- `ejecutar-spec` → implementer  
- `code-review` + rule `code-review-gate` → reviewer  
- `levantar-compose-demo` / `alimentar-bus-pruebas` / `correr-k6-local` → tester  
- `entrega-reto` → cierre / video  
