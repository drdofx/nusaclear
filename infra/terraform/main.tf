resource "random_bytes" "app_key" {
  length = 32
}

resource "random_password" "rail_token" {
  length  = 32
  special = false
}

resource "random_password" "operator_token" {
  length  = 32
  special = false
}

resource "random_password" "postgres_password" {
  length  = 24
  special = false
}

resource "kubernetes_namespace_v1" "nusaclear" {
  metadata {
    name = var.namespace
    labels = {
      "app.kubernetes.io/part-of"     = "nusaclear"
      "app.kubernetes.io/environment" = var.environment
    }
  }
}

resource "kubernetes_secret_v1" "runtime" {
  metadata {
    name      = "nusaclear-secrets"
    namespace = kubernetes_namespace_v1.nusaclear.metadata[0].name
  }

  type = "Opaque"

  data = {
    APP_KEY           = "base64:${random_bytes.app_key.base64}"
    RAIL_TOKEN        = random_password.rail_token.result
    OPERATOR_TOKEN    = random_password.operator_token.result
    POSTGRES_PASSWORD = random_password.postgres_password.result
    ADA_DATABASE_URL  = "postgres://ada:ada_dev@postgres:5432/ada?sslmode=disable"
    RAIL_DATABASE_URL = "postgres://rail:rail_dev@postgres:5432/rail?sslmode=disable"
    BIMA_DATABASE_URL = "postgres://bima:bima_dev@postgres:5432/bima?sslmode=disable"
  }
}

resource "kubernetes_config_map_v1" "runtime" {
  metadata {
    name      = "nusaclear-config"
    namespace = kubernetes_namespace_v1.nusaclear.metadata[0].name
  }

  data = {
    APP_ENV                     = var.environment == "local" ? "local" : "production"
    APP_HOST                    = "0.0.0.0"
    RAIL_URL                    = "http://rail-api:8162"
    BIMA_URL                    = "http://bima-api:8163"
    MAX_TRANSFER_AMOUNT_RP      = tostring(var.max_transfer_amount_rp)
    OTEL_EXPORTER_OTLP_ENDPOINT = var.otel_endpoint
  }
}
