output "namespace" {
  description = "Provisioned Kubernetes namespace."
  value       = kubernetes_namespace_v1.nusaclear.metadata[0].name
}

output "secret_name" {
  description = "Name of the generated Kubernetes runtime secret."
  value       = kubernetes_secret_v1.runtime.metadata[0].name
}

output "configmap_name" {
  description = "Name of the provisioned runtime ConfigMap."
  value       = kubernetes_config_map_v1.runtime.metadata[0].name
}
