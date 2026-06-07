# ─────────────────────────────────────────────
# Outputs — values needed by the application
# After terraform apply, copy these into .env
# ─────────────────────────────────────────────

output "raw_data_bucket_name" {
  description = "S3 bucket for raw review data — set as S3_BUCKET_RAW in .env"
  value       = aws_s3_bucket.raw_data.bucket
}

output "model_artifacts_bucket_name" {
  description = "S3 bucket for ML model artifacts — set as S3_BUCKET_MODELS in .env"
  value       = aws_s3_bucket.model_artifacts.bucket
}

output "reviews_table_name" {
  description = "DynamoDB reviews table — set as DYNAMODB_TABLE_REVIEWS in .env"
  value       = aws_dynamodb_table.reviews.name
}

output "analytics_table_name" {
  description = "DynamoDB analytics table — set as DYNAMODB_TABLE_ANALYTICS in .env"
  value       = aws_dynamodb_table.analytics.name
}

output "app_role_arn" {
  description = "IAM role ARN for the application"
  value       = aws_iam_role.app_role.arn
}

output "aws_region" {
  description = "AWS region — set as AWS_REGION in .env"
  value       = var.aws_region
}

output "kinesis_stream_name" {
  description = "Kinesis stream name (only if enable_kinesis = true)"
  value       = var.enable_kinesis ? aws_kinesis_stream.review_stream[0].name : "disabled"
}

output "ec2_public_ip" {
  description = "Public IP of the API server"
  value       = aws_instance.api_server.public_ip
}

output "ec2_public_dns" {
  description = "Public DNS of the API server"
  value       = aws_instance.api_server.public_dns
}

output "api_url" {
  description = "API base URL"
  value       = "http://${aws_instance.api_server.public_ip}:8080"
}

output "env_file_content" {
  description = "Paste this directly into backend/go-api/.env"
  value       = <<-EOT
    AWS_REGION=${var.aws_region}
    DYNAMODB_TABLE_REVIEWS=${aws_dynamodb_table.reviews.name}
    DYNAMODB_TABLE_ANALYTICS=${aws_dynamodb_table.analytics.name}
    S3_BUCKET_RAW=${aws_s3_bucket.raw_data.bucket}
    S3_BUCKET_MODELS=${aws_s3_bucket.model_artifacts.bucket}
    BEDROCK_MODEL_ID=anthropic.claude-3-haiku-20240307-v1:0
    BEDROCK_EMBEDDING_MODEL_ID=amazon.titan-embed-text-v2:0
    PORT=8080
    DEBUG=true
    RETRAINING_THRESHOLD_F1=0.85
    BATCH_SIZE=100
  EOT
}
