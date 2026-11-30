variable "aws_region" {
  type        = string
  description = "Región AWS si se materializa el stub a prod."
  default     = "us-east-1"
}

variable "project_name" {
  type        = string
  description = "Prefijo de nombres (MSK/ECS/RDS) en un deploy real."
  default     = "fleet-rt"
}

variable "enable_cloud_stubs" {
  type        = bool
  description = "Si true, crea null_resources placeholder (sigue sin gastar $ AWS)."
  default     = false
}

variable "kafka_topic_hot" {
  type        = string
  description = "Nombre lógico topic HOT (Compose local hoy; MSK en prod)."
  default     = "fleet.telemetry.hot.v1"
}

variable "kafka_topic_analytics" {
  type        = string
  description = "Nombre lógico topic ANALYTICS (Compose local hoy; MSK en prod)."
  default     = "fleet.telemetry.analytics.v1"
}
