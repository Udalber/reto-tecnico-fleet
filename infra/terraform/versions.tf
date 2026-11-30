terraform {
  required_version = ">= 1.5.0"

  required_providers {
    # Demo / brief IaC: null evita coste AWS. Sustituir por aws en prod real.
    null = {
      source  = "hashicorp/null"
      version = "~> 3.2"
    }
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

# Provider AWS declarado pero sin recursos activos (count = 0 / stubs).
# No requiere credenciales para `terraform validate` si no se aplica nada.
provider "aws" {
  region                      = var.aws_region
  skip_credentials_validation = true
  skip_requesting_account_id  = true
  skip_metadata_api_check     = true
  access_key                  = "mock"
  secret_key                  = "mock"
}

provider "null" {}
