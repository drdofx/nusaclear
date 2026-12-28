variable "kubeconfig_path" {
  description = "Path to kubeconfig file (local kind/k3s or managed cluster)."
  type        = string
  default     = "~/.kube/config"
}

variable "kubeconfig_context" {
  description = "Optional kubeconfig context name."
  type        = string
  default     = null
}

variable "namespace" {
  description = "Kubernetes namespace for NusaClear."
  type        = string
  default     = "nusaclear"
}

variable "environment" {
  description = "Deployment environment label (local, staging, production)."
  type        = string
  default     = "staging"
}

variable "max_transfer_amount_rp" {
  description = "Per-transfer maximum rupiah amount."
  type        = number
  default     = 10000000
}

variable "otel_endpoint" {
  description = "OpenTelemetry Collector OTLP HTTP endpoint."
  type        = string
  default     = "http://otel-collector:4318"
}
