# =============================================================================
# Stub IaC — brief / entrega (SPEC entrega Ola 6). NO materializa cloud de pago.
# Runtime demo + k6 = Docker Compose local-first (DEC-001).
# =============================================================================

locals {
  tags = {
    Project = var.project_name
    Scope   = "stub-not-prod"
  }
}

# Placeholder documentable: “existiría un cluster MSK / ECS / RDS”.
resource "null_resource" "fleet_cloud_outline" {
  count = var.enable_cloud_stubs ? 1 : 0

  triggers = {
    region     = var.aws_region
    hot        = var.kafka_topic_hot
    analytics  = var.kafka_topic_analytics
    documented = "MSK topics + ECS go-ingest/workers/api + RDS≈Druid + Keyspaces/Cassandra"
  }
}

# --- Recursos AWS comentados / count=0 (mapa mental prod vs Compose) -----------
#
# MSK (bus) — en local: Redpanda en Compose
# resource "aws_msk_cluster" "fleet" {
#   count = 0
#   cluster_name = "${var.project_name}-msk"
#   ...
# }
#
# ECS/Fargate — go-ingest, workers A/B, FastAPI — en local: servicios Compose
# resource "aws_ecs_cluster" "fleet" {
#   count = 0
#   name  = "${var.project_name}-ecs"
# }
#
# RDS Postgres ≈ Druid analítico — en local: postgres + Metabase
# resource "aws_db_instance" "analytics" {
#   count = 0
#   ...
# }
#
# Cassandra HOT — en local: cassandra Compose; prod podría ser Keyspaces
# resource "aws_keyspaces_keyspace" "fleet_hot" {
#   count = 0
#   name  = "fleet_hot"
# }

module "outline" {
  source = "./modules/outline"

  project_name = var.project_name
  enabled      = var.enable_cloud_stubs
}
