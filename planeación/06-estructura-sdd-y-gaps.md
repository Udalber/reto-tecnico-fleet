# Estructura SDD maquetada + gaps

## Ya creado

```
reto_tecnico/
├── AGENTS.md
├── .prd/OBJETIVO.md
├── .cursor/
│   ├── agents/README.md
│   ├── decisiones/index.html + DEC-001-...
│   ├── rules/          (vacío — llenar cuando el agente falle 2×)
│   └── skills/         (vacío — primera skill: ejecutar-spec)
├── specs/{architecture,features,nfr}/
├── apps/{api,web,mobile}/
├── packages/shared/
├── infra/{docker,k6,terraform}/
├── docs/auditoria-ia/
├── scripts/
└── planeación/
```

## Faltaría (próximas iteraciones, aún sin código de producto)

1. **Skill `ejecutar-spec`** — playbook: leer spec → implementar → verifier.
2. **Rules mínimas** — architecture.mdc (capas), no-blocking.mdc (async).
3. **Specs seed** — ingest-kafka, persist-cassandra, dashboard-sse, agent-nl, mobile-offline, chaos-k6.
4. **DEC-002** — modelado Cassandra (partition keys / time buckets) en HTML.
5. **DEC-003** — perfiles Compose `demo` vs `full` y qué se mockea.
6. **Plantilla HTML** de decisión reutilizable.
7. **Guion de captura de auditoría IA** desde el primer Agent chat.
8. **README raíz** (cuando exista scaffold).
9. **Puente agentes ↔ HTML** — en AGENTS.md ya se indica leer `.cursor/decisiones/`; Cursor lee HTML bien si se `@` cita.
