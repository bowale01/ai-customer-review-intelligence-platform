# Terraform — Infrastructure as Code

Manages all AWS resources for the AI Customer Review Intelligence Platform.

## What Gets Created

| Resource | Type | Monthly Cost |
|----------|------|-------------|
| `review-intelligence-raw-data-*` | S3 bucket | ~$0.01 |
| `review-intelligence-models-*` | S3 bucket | ~$0.01 |
| `review-intelligence-reviews-dev` | DynamoDB table | ~$0.01 |
| `review-intelligence-analytics-dev` | DynamoDB table | ~$0.01 |
| `review-intelligence-app-role-dev` | IAM role | Free |
| `review-intelligence-billing-alarm-dev` | CloudWatch alarm | Free |
| `review-intelligence-dev` | CloudWatch dashboard | Free |
| `/aws/bedrock/review-intelligence-dev` | CloudWatch log group | ~$0.50 |
| `review-intelligence-guardrail-dev` | Bedrock Guardrail | Free |
| Kinesis stream (optional) | Kinesis | ~$15/month |

**Total: ~$1–2/month** (Kinesis disabled by default)

---

## Prerequisites

1. [Install Terraform](https://developer.hashicorp.com/terraform/install) (v1.6+)
2. AWS CLI configured: `aws configure`
3. Bedrock model access enabled in AWS Console → Bedrock → Model Access

---

## Commands

```bash
# First time setup
terraform init

# See what will be created (safe — no changes made)
terraform plan

# Create all resources
terraform apply

# Get .env values for the Go API
terraform output env_file_content

# Destroy everything (stops all charges)
terraform destroy
```

---

## After Apply

Copy the output into `backend/go-api/.env`:

```bash
terraform output env_file_content
```

It prints the complete `.env` file content — just paste it in.

---

## Enabling Optional Resources

**Kinesis streaming** (adds ~$15/month):
```hcl
# terraform.tfvars
enable_kinesis = true
```

**SageMaker endpoint** (adds ~$115/month):
```hcl
# terraform.tfvars
enable_sagemaker_endpoint = true
```

---

## Remote State (Recommended for Teams)

Uncomment the `backend "s3"` block in `main.tf` after creating the bucket:

```bash
aws s3 mb s3://review-platform-tfstate-YOUR-ACCOUNT-ID --region us-east-1
```

This stores `terraform.tfstate` in S3 instead of locally — safer and shareable.

---

## File Structure

```
terraform/
├── main.tf           ← Provider config + remote state backend
├── variables.tf      ← Input variable definitions
├── terraform.tfvars  ← Your variable values (gitignored)
├── s3.tf             ← S3 buckets (raw data + model artifacts)
├── dynamodb.tf       ← DynamoDB tables (reviews + analytics)
├── iam.tf            ← IAM role + least-privilege policies
├── bedrock.tf        ← Bedrock logging + Guardrails
├── kinesis.tf        ← Kinesis stream (optional)
├── monitoring.tf     ← CloudWatch billing alarm + dashboard
├── outputs.tf        ← Resource names for .env
└── .gitignore        ← Excludes tfstate and .terraform/
```
