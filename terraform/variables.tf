variable "aws_region" {
  description = "AWS region to deploy resources"
  type        = string
  default     = "us-east-1"
}

variable "project_name" {
  description = "Project name used for resource naming"
  type        = string
  default     = "review-intelligence"
}

variable "environment" {
  description = "Deployment environment"
  type        = string
  default     = "dev"

  validation {
    condition     = contains(["dev", "staging", "prod"], var.environment)
    error_message = "Environment must be dev, staging, or prod."
  }
}

variable "enable_kinesis" {
  description = "Enable Kinesis streaming (adds ~$15/month — only needed for prod)"
  type        = bool
  default     = false
}

variable "enable_sagemaker_endpoint" {
  description = "Enable SageMaker real-time endpoint (adds ~$115/month — skip for demo)"
  type        = bool
  default     = false
}

variable "billing_alarm_threshold" {
  description = "Monthly spend threshold in USD to trigger billing alarm"
  type        = number
  default     = 10
}
