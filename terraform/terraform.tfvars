# ─────────────────────────────────────────────
# Terraform variable values
# Edit these before running terraform apply
# ─────────────────────────────────────────────

aws_region   = "us-east-1"
project_name = "review-intelligence"
environment  = "dev"

# Set to true only if you need real-time streaming (~$15/month extra)
enable_kinesis = false

# Set to true only if you need a live SageMaker endpoint (~$115/month extra)
enable_sagemaker_endpoint = false

# Get a CloudWatch alert when monthly spend exceeds this amount
billing_alarm_threshold = 10
