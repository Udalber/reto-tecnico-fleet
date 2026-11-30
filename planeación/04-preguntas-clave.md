# Preguntas clave del proceso

Preguntas para cerrar **antes de codear**. Cada una debe tener respuesta explícita o supuesto documentado (ADR / plan).

---

## A. Producto y demo

1. ¿Cuál es el **único flujo** que debe impresionar en los 5–10 min de video?
2. ¿Qué queda **fuera de alcance** aunque “quede bonito” (Druid, multi-cuenta AWS, Cassandra, etc.)?
3. ¿Quién es el usuario primario en la demo: operador web, conductor, o ambos con peso desigual?

## B. Scope vs tiempo (8–12 h)

4. ¿Congelamos scope a la mitad del timebox aunque falten piezas “nice”?
5. ¿Preferimos **un slice E2E completo** (móvil → bus → DB → web → agente) o profundidad backend + stubs FE/móvil?
6. ¿Cuál es el plan B si Kafka + Timescale + RN no caben en la máquina local?

## C. Stack y arquitectura

7. ¿Monolito modular con bus, o microservicios reales? ¿Por qué a este nivel de seniority?
8. ¿Bus: Kafka real, Redpanda, RabbitMQ, o NATS? ¿Qué señal da al evaluador?
9. ¿Persistencia: TimescaleDB, Postgres+hypertables, o otra TSDB? ¿Cómo justificamos “miles de dispositivos”?
10. ¿Backend en Go, .NET, Node, u otro? ¿Alineamos al brief o a velocidad/calidad demostrable?
11. ¿Web: Next.js o SPA React pura? ¿Importa para WS/SSE?
12. ¿Móvil: React Native/Expo o Flutter? ¿Offline con SQLite/WatermelonDB — qué mínimo es creíble?

## D. Agente NL

13. ¿El agente consulta solo estado en DB/API (tools) o también RAG/docs?
14. ¿LLM real (API key) o modo demo con motor de reglas + LLM opcional?
15. ¿Cómo evitamos que el agente invente vehículos que no existen?

## E. Resiliencia, caos e idempotencia

16. ¿Circuit breaker entre qué pares de servicios (lista concreta)?
17. ¿Cómo tratamos el 10% de duplicados del k6 (idempotency key / dedup)?
18. ¿El 5% de errores se simula en productor, consumer, o ambos?

## F. Infra y entregables

19. ¿Compose levanta “todo” o un perfil `demo` + perfil `full` documentado?
20. ¿IaC: Terraform mínimo (VPC/ECS/RDS stub) o CDK? ¿Deploy real o solo código + explicación?
21. ¿CI móvil: GitHub Actions que solo build/lint, o Fastlane hasta store (improbable en 12 h)?

## G. Entorno agéntico Cursor (parte evaluada)

22. ¿Qué va en `AGENTS.md` vs rules con globs vs skill de entrega?
23. ¿Cómo capturamos en vivo los ≥2 casos de auditoría IA sin inventarlos al final?
24. ¿Qué mostramos exactamente en los 2 minutos de aceleración agéntica del video?

## H. Evaluación y narrativa

25. ¿Optimizamos para: claridad arquitectónica, producto demoable, u operabilidad (compose/IaC)? Elige **un primario**.
26. ¿Cuáles son los **3 tradeoffs** que el README debe gritar?
27. ¿Qué frase resume la tesis del video? (ej. “IA como exoesqueleto bajo Clean Architecture y criterio ejecutivo de recursos”)

---

## Umbral para pasar a código

No abrir Agent Mode de features hasta tener respuesta (o supuesto escrito) al menos a:

- **1, 2, 5, 7, 8, 9, 13, 22, 25**
