# Stack: frameworks Python + costo AWS

Investigación con agentes: [Flask](41ce6209-8169-4816-9b6c-88841b9c8ca5) · [FastAPI](a538c46c-a324-4622-b796-7cdaf019fd10) · [Otros async](090dcd24-e823-4990-9997-3c8b1653f983).  
Decisión formal: `.cursor/decisiones/DEC-001-stack-y-runtime.html`.

---

## Comparativa corta

| Framework | Concurrencia | Veredicto reto |
|-----------|--------------|----------------|
| **Flask** | WSGI; `async def` no multiplica requests | **No** como principal |
| **FastAPI** | ASGI + asyncio; WS/SSE maduros; ecosistema agentes | **Sí — elegido** |
| Litestar | Similar a FastAPI + DI fuerte | Alternativa válida |
| Starlette puro | Máximo control ASGI | Alternativa “menos magia” |
| BlackSheep / Sanic | Throughput HTTP a veces alto | Riesgo DX en 8–12 h |
| Quart / Django Channels | Posible / pesado | Evitar aquí |

**Honestidad vs Go:** ningún framework Python “es Go”. Compites en I/O async + workers + arquitectura; Go queda como hot path futuro si el volumen lo exige.

---

## Dinero: local vs AWS (Kafka + Cassandra)

| Opción | Estimación / realidad | Uso recomendado |
|--------|----------------------|-----------------|
| Docker local Kafka + Cassandra | Costo ≈ tu máquina | **Dev + k6 + demo principal** |
| Amazon MSK provisioned | Ej. 3× `kafka.m7g.large` ≈ **~$447/mes** solo brokers (antes storage/transfer) | Evitar para pruebas duras |
| MSK Serverless | Cluster-hours altos (~$0.75/h + particiones + GB) | Solo experimentación corta |
| Amazon Keyspaces | Barato a bajo volumen; **muy caro** a alto QPS (puede ser múltiples del self-hosted) | No para k6 agresivo |
| EC2 self-managed Cassandra+Kafka | Sigue siendo $/hora + disco + olvidos de apagar | Solo si apagas siempre |

**Regla del reto:** Compose local para pegarle duro al sistema; AWS = Terraform + narrativa + (opcional) demo mínima apagable. El brief lo autoriza (mocks / free tier / criterio ejecutivo).

---

## Stack cerrado del proyecto

Python **FastAPI** · React · React Native · Kafka · Cassandra · AWS (IaC, selectivo) · Compose local-first.
