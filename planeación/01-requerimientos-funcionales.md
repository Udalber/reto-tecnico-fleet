# Requerimientos funcionales por capas

Reinterpretación del enunciado (ver `transcrib.md`) sin stack cerrado.  
Objetivo del MVP: **Portal Corporativo de Monitoreo de Flotas** con telemetría, agente NL y app de campo.

---

## Capa 0 — Intención de evaluación (meta-requisito)

Esto no es un feature del producto; es lo que realmente miden.

| ID | Requisito | Implicación |
|----|-----------|-------------|
| M0.1 | Orquestar IA agéntica (no “picar CRUD a mano”) | El proceso de trabajo cuenta tanto como el código |
| M0.2 | Clean Architecture / DDD / SOLID visibles | Capas, límites, dominio sin frameworks |
| M0.3 | Auditar y corregir sugerencias deficientes de la IA | Documentar ≥2 casos concretos |
| M0.4 | Criterio ejecutivo bajo recursos limitados | Mocks / free tier / subset de contenedores válidos si se justifican |
| M0.5 | Entrega en 8–12 h efectivas | Scope MVP + slice vertical demoable > completar todo al 40% |

---

## Capa 1 — Actores y valor de negocio

| Actor | Qué necesita | Valor |
|-------|--------------|-------|
| Operador de flota (web) | Ver mapa, alertas, preguntar al agente | Decisión operativa en tiempo casi real |
| Conductor (móvil) | Enviar ubicación aunque no haya red | Continuidad de telemetría en campo |
| Sistema / pipeline | Ingerir, desacoplar, persistir, servir | Escalabilidad y resiliencia bajo concurrencia |
| Evaluador / arquitectura | Ver decisiones, IaC, auditoría IA, video | Señales de seniority |

---

## Capa 2 — Capacidades funcionales (producto)

### 2.A Ingesta orientada a eventos (Backend)

| ID | Requisito | Criterio de aceptación (MVP) |
|----|-----------|------------------------------|
| F-A1 | Ingesta asíncrona vía bus de eventos | Un evento de telemetría publicado se procesa desacoplado del productor |
| F-A2 | Persistencia pensada para alta frecuencia / series de tiempo | Modelo y justificación para miles de dispositivos; escritura/consulta de trayectoria o estado reciente |
| F-A3 | Resiliencia entre servicios | Circuit breaker (o equivalente demostrado) ante fallos de dependencia |

### 2.B Agente operativo (IA integrada)

| ID | Requisito | Criterio de aceptación (MVP) |
|----|-----------|------------------------------|
| F-B1 | Agente en backend sobre estado de vehículos | Consulta NL → respuesta basada en estado actual (no alucinación libre sin datos) |
| F-B2 | Caso ejemplo del brief | Responder algo equivalente a: vehículos detenidos >20 min en zonas críticas |

### 2.C Portal corporativo (Web)

| ID | Requisito | Criterio de aceptación (MVP) |
|----|-----------|------------------------------|
| F-C1 | Dashboard reactivo | Mapa + alertas actualizadas vía WebSocket o SSE |
| F-C2 | Chat con IA | UI de chat conectada al agente operativo |

### 2.D App móvil del conductor

| ID | Requisito | Criterio de aceptación (MVP) |
|----|-----------|------------------------------|
| F-D1 | Envío de coordenadas | App publica posición hacia la pipeline de telemetría |
| F-D2 | Offline-first | Sin red: persistencia local; al reconectar: sync en lote |
| F-D3 | CI/CD móvil | Archivos de automatización (Fastlane y/o GitHub Actions) presentes y documentados |

### 2.E Infra, caos y testing

| ID | Requisito | Criterio de aceptación (MVP) |
|----|-----------|------------------------------|
| F-E1 | Carga / caos | Script (k6/JMeter) simula cientos de vehículos; ~10% duplicados; ~5% errores |
| F-E2 | Docker Compose | Stack local orquestable (o subset justificado) |
| F-E3 | IaC cloud | Scripts Terraform o AWS CDK (aunque el deploy real sea parcial/free tier) |

---

## Capa 3 — Requisitos no funcionales (implícitos del nivel senior)

| ID | Área | Expectativa |
|----|------|-------------|
| NF1 | Concurrencia | Pipeline pensada para muchos productores |
| NF2 | Idempotencia / duplicados | El 10% de duplicados del caos no corrompe el dominio |
| NF3 | Observabilidad mínima | Logs/health suficientes para demo y debugging |
| NF4 | Seguridad básica | Sin secrets en repo; inputs del agente controlados |
| NF5 | Reproducibilidad | README permite levantar (o mockear) el MVP |
| NF6 | Historial Git | Commits estructurados (narrativa de trabajo, no dump único) |

---

## Capa 4 — Entregables contractuales

| ID | Entregable | Notas |
|----|------------|-------|
| E1 | Repo público GitHub/GitLab | Propiedad del candidato |
| E2 | README con ejecución + IaC | Incluye auditoría de IA |
| E3 | Auditoría de IA (≥2 casos) | Enfoque deficiente de la IA → refactor forzado por criterio humano |
| E4 | Video 5–10 min (YouTube unlisted) | Arquitectura + demo + **2 min de entorno agéntico** (rules/contexto/prompts) |

---

## Capa 5 — Fuera de alcance explícito / libre elección

**Libre (el brief lo permite):** stack concreto (no estás obligado a Go/.NET/Kafka/Timescale/Druid/AWS Control Tower).

**No es el foco de evaluación:** “completar el qué” como trabajo gratis de producción.

**Criterio ejecutivo válido:** mocks ligeros, free tiers, no levantar todos los contenedores si se justifica en sustentación.

---

## Capa 6 — Priorización sugerida para slice vertical (propuesta de planeación)

Orden orientado a demo en <5–8 min de video + README:

1. **Contrato de telemetría** (evento + persistencia de estado/serie)  
2. **Ingesta → bus → consumer → store** (aunque Kafka sea Redpanda/RabbitMQ local)  
3. **API de lectura + stream (WS/SSE)**  
4. **Dashboard: mapa + alertas**  
5. **Agente NL sobre estado real** + chat web  
6. **Móvil offline-first** (aunque sea Expo/RN mínimo) + sync  
7. **k6 + compose + esqueleto IaC + CI móvil**  
8. **Auditoría IA + video + pulido README**

Todo lo que no alimente ese slice se marca como deuda consciente documentada.
