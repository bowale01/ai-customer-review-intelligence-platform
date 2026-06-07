terraform {
  required_version = ">= 1.6.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }

  # Remote state — keeps tfstate in S3 so it's safe and shareable
  # Uncomment after creating the bucket manually once:
  #   aws s3 mb s3://review-platform-tfstate-YOUR-ACCOUNT-ID
  #
  # backend "s3" {
  #   bucket = "review-platform-tfstate-YOUR-ACCOUNT-ID"
  #   key    = "review-intelligence/terraform.tfstate"
  #   region = "us-east-1"
  # }
}

provider "aws" {
  region  = var.aws_region
  profile = "debolek"

  default_tags {
    tags = {
      Project     = var.project_name
      Environment = var.environment
      ManagedBy   = "Terraform"
    }
  }
}
