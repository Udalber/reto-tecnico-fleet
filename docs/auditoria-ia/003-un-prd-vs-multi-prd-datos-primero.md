# Caso 003 — Un solo PRD vs multi-PRD con datos como foco

- **Fecha:** iteración temprana de scope / SDD (pre-olas de implementación)
- **Qué sugirió la IA:** condensar el take-home en **un único PRD** y, al bajar a specs, tratar el **servicio Go** como centro del diseño (como si el reto fuera “el gateway”).
- **Por qué era deficiente:** el espectro del desafío cubre varias capas y servicios (ingesta, bus de eventos, HOT, analítico/BI, lectura/agente, UI web, móvil, simulación, carga). Un solo PRD aplana contratos y prioridades; centrar specs en Go deja el **modelo de datos y el ciclo de vida del evento** como consecuencia del código, no como dueño del diseño.
- **Qué se forzó (criterio humano):**
  1. Dividir el producto en **varios PRDs** alineados a capas (`00` maestro + hijos `10`…`60`).
  2. En una segunda iteración, anteponer e insistir en el **PRD de datos (`10`)** como foco del desarrollo: diccionario, contratos JSON, Cassandra HOT, Postgres/BI.
  3. Reordenar el trabajo SDD para que Go/workers/API **implementen** esos contratos, no los inventen.
- **Resultado / estándar aplicado:** SDD con PRDs por bounded context; datos primero; specs hijas trazables. Evidencia en `PRD/`, `specs/10-datos/`, `DEC-003`, bitácora de olas.
- **Evidencia:** `PRD/00-DESAFIO.md` · `PRD/10-DATOS.md` · `specs/10-datos/` · `.cursor/decisiones/DEC-003-PRD-specs.html`
