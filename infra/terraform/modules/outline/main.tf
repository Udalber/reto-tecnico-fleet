variable "project_name" {
  type = string
}

variable "enabled" {
  type    = bool
  default = false
}

resource "null_resource" "module_marker" {
  count = var.enabled ? 1 : 0

  triggers = {
    project = var.project_name
    note    = "Módulo stub: agrupa labels para un futuro stack MSK/ECS/RDS."
  }
}

output "marker_id" {
  value = try(null_resource.module_marker[0].id, "disabled")
}
