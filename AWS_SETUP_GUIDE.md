# AWS Setup Guide

## Prerequisites

- AWS account with CLI configured (`aws configure`)
- [Terraform v1.6+](https://developer.hashicorp.com/terraform/install)
- Go 1.22+ installed
- Node.js 18+ installed

Verify everything is ready:

```bash
aws sts get-caller-identity     # confirms AWS CLI works
terraform --version             # confirms Terraform installed
go version                      # confirms Go installed
node --version                  # confirms Node installed
```

---

## Step 1: Enable Bedrock Model Access (5 minutes)

Before deploying, enable the AI models you'll use:

1. Go to **AWS Console → Amazon Bedrock → Model Access**
2. Click **Manage model access**
3. Enable these models:
   - **Claude 3 Haiku** (Anthropic) — cheapest, used for summaries
   - **Titan Text Embeddings V2** (Amazon) — used for RAG
4. Click **Save changes** — approval is near-instant

---

## Step 2: Deploy Infrastructure with Terraform (5 minutes)

```bash
cd terraform

# Download AWS provider
terraform init

# Preview what will be created — no changes yet
terraform plan

# Create all resources
terraform apply
```

Type `yes` when prompted. Takes about 60 seconds.

**What gets created:**
- 2 S3 buckets (raw data + model artifacts)
- 2 DynamoDB tables (reviews + analytics)
- IAM role with least-privilege policies
- Bedrock Guardrail (content safety)
- CloudWatch billing alarm ($10 threshold)
- CloudWatch dashboard

---

## Step 3: Configure the Go API (2 minutes)

After `terraform apply` completes, get your `.env` values:

```bash
terraform output env_file_content
```

Copy the output and paste it into `backend/go-api/.env`:

```bash
cd ..\backend\go-api
copy .env.example .env
# Open .env and paste the terraform output
```

It will look like this:

```
AWS_REGION=us-east-1
DYNAMODB_TABLE_REVIEWS=review-intelligence-reviews-dev
DYNAMODB_TABLE_ANALYTICS=review-intelligence-analytics-dev
S3_BUCKET_RAW=review-intelligence-raw-data-123456789012-dev
S3_BUCKET_MODELS=review-intelligence-models-123456789012-dev
BEDROCK_MODEL_ID=anthropic.claude-3-haiku-20240307-v1:0
BEDROCK_EMBEDDING_MODEL_ID=amazon.titan-embed-text-v2:0
PORT=8080
DEBUG=true
RETRAINING_THRESHOLD_F1=0.85
BATCH_SIZE=100
```

---

## Step 4: Start the Go API (1 minute)

```bash
cd backend\go-api
go mod tidy
go run .
```

Server starts on **http://localhost:8080**

---

## Step 5: Start the Frontend (1 minute)

```bash
cd frontend
npm run dev
```

Open **http://localhost:3000**

---

## Step 6: Test Real AWS Calls

Submit a review (calls DynamoDB + Comprehend):

```bash
curl -X POST http://localhost:8080/api/v1/reviews ^
  -H "Content-Type: application/json" ^
  -d "{\"product_id\":\"HEADPHONE-001\",\"user_id\":\"test_user\",\"rating\":4.0,\"title\":\"Great sound\",\"body\":\"These headphones have amazing bass and clear highs. The noise cancellation works perfectly on my commute.\",\"language\":\"en\"}"
```

Test sentiment analysis (calls Amazon Comprehend):

```bash
curl -X POST http://localhost:8080/api/v1/analytics/sentiment ^
  -H "Content-Type: application/json" ^
  -d "{\"text\":\"Amazing sound quality but the battery dies too fast.\",\"language\":\"en\"}"
```

Test AI summary (calls Amazon Bedrock):

```bash
curl -X POST http://localhost:8080/api/v1/analytics/summarize ^
  -H "Content-Type: application/json" ^
  -d "{\"reviews\":[\"Great sound but battery is weak\",\"Noise cancellation is incredible\",\"Broke after 3 days\"],\"product_name\":\"ProSound X500\"}"
```

---

## Cost Breakdown

| Service | Monthly Cost |
|---------|-------------|
| Comprehend (~1K calls) | ~$1.00 |
| Bedrock Claude Haiku | ~$0.50 |
| Translate (~100K chars) | ~$1.50 |
| DynamoDB (on-demand) | ~$0.01 |
| S3 (~100MB) | ~$0.01 |
| CloudWatch logs | ~$0.50 |
| **Total** | **~$3–4/month** |

Optional extras:
- ECS Fargate (Go API hosted): +$9–18/month
- Kinesis stream: +$15/month (`enable_kinesis = true`)
- SageMaker endpoint: +$115/month (`enable_sagemaker_endpoint = true`)

---

## Troubleshooting

| Error | Fix |
|-------|-----|
| `AccessDeniedException` | Check IAM role policies in `terraform/iam.tf` |
| `ResourceNotFoundException` (DynamoDB) | Run `terraform apply` first |
| `NoSuchBucket` (S3) | Run `terraform apply` first |
| `go: module not found` | Run `go mod tidy` |
| Bedrock `AccessDeniedException` | Enable model access in Bedrock console (Step 1) |
| `Error: No valid credential sources` | Run `aws configure` |

---

## Cleanup — Stop All Charges

```bash
cd terraform
terraform destroy
```

Type `yes` when prompted. Deletes everything Terraform created.

> Note: S3 buckets must be empty before deletion. Terraform handles this automatically.

---

## Optional: Remote State (Recommended)

Store `terraform.tfstate` in S3 instead of locally:

```bash
# Create state bucket once
aws s3 mb s3://review-platform-tfstate-YOUR-ACCOUNT-ID --region us-east-1
aws s3api put-bucket-versioning ^
  --bucket review-platform-tfstate-YOUR-ACCOUNT-ID ^
  --versioning-configuration Status=Enabled
```

Then uncomment the `backend "s3"` block in `terraform/main.tf` and run `terraform init` again.
