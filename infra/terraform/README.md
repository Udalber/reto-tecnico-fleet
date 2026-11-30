# infra/terraform — stub IaC (entrega)

Outline creíble para el brief: **no** sustituye el runtime local.

| Entorno | Qué corre |
|---------|-----------|
| **Demo / k6 / smoke** | [`infra/docker`](../docker/) Compose (Redpanda, Cassandra, Postgres, Metabase, go-ingest, workers, api, web) |
| **Prod (hipotético)** | MSK (2 topics) · ECS/Fargate (ingest + workers + FastAPI) · RDS Postgres≈Druid · Cassandra/Keyspaces HOT · secretos en SSM/Secrets Manager |

## Qué hay aquí

- `versions.tf` — providers `null` + `aws` (credenciales mock; skip validation)
- `variables.tf` / `outputs.tf`
- `main.tf` — `null_resource` opcional (`enable_cloud_stubs`) + recursos AWS **comentados / count=0**
- `modules/outline` — módulo stub

## Comandos (sin gastar $)

```bash
cd infra/terraform
terraform init
terraform validate
# terraform plan -var='enable_cloud_stubs=true'   # solo null_resource
# NO aplicar MSK/ECS/RDS en esta fase del reto
```

## No negociable

k6 y demos **nunca** contra MSK/Druid de pago (DEC-001, SPEC-20-04).
