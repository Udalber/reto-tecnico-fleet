output "runtime_note" {
  description = "Recordatorio: demo/k6 usan Compose, no este stub."
  value       = "Local demo = infra/docker. Este Terraform es outline IaC sin apply de pago."
}

output "topics" {
  value = {
    hot       = var.kafka_topic_hot
    analytics = var.kafka_topic_analytics
  }
}

output "cloud_stub_enabled" {
  value = var.enable_cloud_stubs
}
