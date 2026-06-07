# Deployment Guide

## Prerequisites

- AWS account with CLI configured (`aws sso login`)
- Terraform v1.6+ installed
- Go 1.22+ installed
- Node.js 18+ installed

## Step 1: Deploy Infrastructure

```bash
cd terraform
terraform init
terraform plan
terraform apply
```

This creates:
- EC2 instance (t3.micro) running the Go API
- 2 S3 buckets (raw data + model artifacts)
- 2 DynamoDB tables (reviews + analytics)
- IAM role with least-privilege policies
- SageMaker notebook instance
- Bedrock Guardrail (PII/toxicity/injection filtering)
- CloudWatch billing alarm ($10 threshold)
- CloudWatch monitoring dashboard

Deployment takes approximately 3 minutes.

## Step 2: Verify API Server

After `terraform apply` completes, the output shows the API URL:

```bash
terraform output api_url
# http://X.X.X.X:8080
```

Test the health endpoint:

```bash
curl http://X.X.X.X:8080/health
```

Expected response:
```json
{
  "status": "healthy",
  "service": "AI Customer Review Intelligence Platform",
  "version": "1.0.0",
  "region": "us-east-1"
}
```

## Step 3: Enable Bedrock Models

1. AWS Console → Amazon Bedrock → Model Access
2. Enable: Claude 3 Haiku (Anthropic) + Titan Embeddings V2 (Amazon)
3. Wait 1-2 minutes for approval

## Step 4: Run Frontend Locally

```bash
cd frontend
npm install
npm run dev
```

Open http://localhost:3000

## Step 5: Test API Endpoints

```bash
# Submit a review
curl -X POST http://X.X.X.X:8080/api/v1/reviews \
  -H "Content-Type: application/json" \
  -d '{"product_id":"HEADPHONE-001","user_id":"test","rating":4.0,"title":"Great sound","body":"Amazing bass and noise cancellation","language":"en"}'

# Analyze sentiment
curl -X POST http://X.X.X.X:8080/api/v1/analytics/sentiment \
  -H "Content-Type: application/json" \
  -d '{"text":"The battery dies too fast but sound is incredible","language":"en"}'

# Get pipeline metrics
curl http://X.X.X.X:8080/api/v1/pipeline/metrics
```

## Destroying Infrastructure

To remove all AWS resources and stop all charges:

```bash
# Empty S3 buckets first (required for versioned buckets)
aws s3 rm s3://BUCKET-NAME --recursive

# Destroy everything
cd terraform
terraform destroy -auto-approve
```

All resources are deleted within 3 minutes. No ongoing charges remain.

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────┐
│ React Dashboard (localhost:3000)                          │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│ Go API (EC2 t3.micro — port 8080)                       │
└──┬──────────┬──────────┬──────────┬─────────────────────┘
   │          │          │          │
   ▼          ▼          ▼          ▼
Comprehend  Bedrock   Translate   SageMaker
   │          │          │          │
   └──────────┴──────────┴──────────┘
                    │
         ┌─────────▼─────────┐
         │ DynamoDB │   S3   │
         └──────────┴────────┘
```

## Deployment Evidence

Screenshots of the running infrastructure are stored in `screenshots/aws/`:

- EC2 instance (running)
- EC2 Instance Connect terminal (server active)
- DynamoDB tables
- S3 buckets with data
- SageMaker notebook (InService)
- Bedrock Guardrail (configured + tested)
- CloudWatch dashboard
- API health endpoint response

## Cost During Demo

| Resource | Duration | Cost |
|----------|----------|------|
| EC2 t3.micro | ~2 hours | $0.02 |
| SageMaker ml.t3.medium | ~5 minutes | $0.004 |
| DynamoDB (on-demand) | ~2 hours | $0.001 |
| S3 storage | ~2 hours | $0.001 |
| Bedrock Guardrail | ~2 hours | $0.00 |
| **Total** | | **~$0.03** |

Infrastructure was destroyed after testing to avoid ongoing charges.
