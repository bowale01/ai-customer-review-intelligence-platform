# AI Customer Review Intelligence Platform

An AI-powered platform that automatically analyzes customer product reviews at scale — extracting sentiment, discovering topics, detecting fraud, generating summaries, and autonomously responding to customer feedback using AWS managed AI services.

Built with **Go**, **React**, **Python**, **Terraform**, and **AWS AI/ML services**.

---

## Demo

![Dashboard](screenshots/dashboard.png)

> **Note:** AWS infrastructure was deployed, tested, and destroyed after capturing evidence. Screenshots of all AWS resources (EC2, DynamoDB, S3, SageMaker, Bedrock Guardrails) are in `screenshots/aws/`. Infrastructure can be redeployed in 3 minutes with `terraform apply`.

---

## What It Does

Businesses receive thousands of customer reviews daily. Reading them manually is impossible. This platform ingests reviews from any source and gives product teams instant, actionable intelligence:

- **Sentiment Analysis** — Know instantly if customers are happy or angry, with confidence scores
- **Topic Discovery** — AI groups reviews by theme (battery life, build quality, shipping) without predefined categories
- **Fraud Detection** — Catches fake and spam reviews before they pollute your data
- **AI Summaries** — Condenses hundreds of reviews into a 3-sentence executive brief
- **Autonomous Responses** — AI agent reads a complaint, checks your policies, and drafts a reply
- **Multilingual Support** — Analyzes reviews in any language, translates to English for unified reporting
- **Trend Forecasting** — Predicts future review volume and sentiment shifts
- **RAG-powered Q&A** — Answer questions grounded in actual review data (no hallucination)
- **Responsible AI** — Bias detection, Model Cards, Guardrails, compliance monitoring

---

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    React Dashboard (Port 3000)                    │
│   Dashboard │ Reviews │ AI Summary │ ML Metrics │ GenAI Lab     │
│   Responsible AI                                                 │
└────────────────────────┬────────────────────────────────────────┘
                         │ HTTP
┌────────────────────────▼────────────────────────────────────────┐
│              Go API Server — Gin (Port 8080)                     │
│  /api/v1/reviews  │  /api/v1/analytics  │  /api/v1/pipeline     │
└──┬──────────┬──────────┬──────────┬──────────┬──────────────────┘
   │          │          │          │          │
   ▼          ▼          ▼          ▼          ▼
Comprehend  Bedrock   Translate  Transcribe  SageMaker
(Sentiment) (GenAI)   (Multilang) (Speech)   (Custom ML)
   │          │          │          │          │
   └──────────┴──────────┴──────────┴──────────┘
                         │
              ┌──────────▼──────────┐
              │  DynamoDB  │   S3   │
              │  (Reviews) │ (Raw)  │
              └────────────┴────────┘

Infrastructure: Terraform (IaC)
  └── EC2, S3, DynamoDB, IAM, SageMaker, Bedrock Guardrails, CloudWatch
```

---

## AWS Deployment (Completed & Destroyed)

The platform was fully deployed to AWS, tested, and then destroyed to avoid ongoing charges. Evidence is in `screenshots/aws/`.

**What was deployed:**

| Resource | Service | Purpose |
|----------|---------|---------|
| `review-intelligence-api-server-dev` | EC2 (t3.micro) | Go API server |
| `review-intelligence-reviews-dev` | DynamoDB | Review storage |
| `review-intelligence-analytics-dev` | DynamoDB | Analytics metrics |
| `review-intelligence-raw-data-*` | S3 | Raw data lake |
| `review-intelligence-models-*` | S3 | ML model artifacts |
| `review-intelligence-app-role-dev` | IAM | Least-privilege role |
| `review-intelligence-notebook-dev` | SageMaker | ML experimentation |
| `review-intelligence-guardrail-dev` | Bedrock Guardrails | PII/toxicity filtering |
| `review-intelligence-billing-alarm-dev` | CloudWatch | Cost monitoring |
| `review-intelligence-dev` | CloudWatch Dashboard | Observability |

**Deployment commands:**
```bash
cd terraform
terraform init
terraform plan
terraform apply       # deploys in ~3 minutes
terraform destroy     # tears down everything
```

**Cost during demo:** ~$0.50 (EC2 running ~2 hours + SageMaker ~5 minutes)

---

## Tech Stack

| Layer | Technology |
|-------|-----------|
| API Server | Go 1.22 + Gin |
| ML Training | Python 3.11 + scikit-learn |
| Frontend | React 18 + Tailwind CSS + Recharts |
| Sentiment / NLP | Amazon Comprehend |
| Generative AI | Amazon Bedrock (Claude 3 Haiku) |
| Custom ML Models | Amazon SageMaker AI |
| Translation | Amazon Translate |
| Speech-to-Text | Amazon Transcribe |
| Database | Amazon DynamoDB |
| Object Storage | Amazon S3 |
| Content Safety | Amazon Bedrock Guardrails |
| Infrastructure | Terraform |
| Monitoring | Amazon CloudWatch |

---

## Project Structure

```
Customer_Review_Intelligence_Platform/
├── backend/
│   ├── go-api/                      ← Production API (Go)
│   │   ├── main.go
│   │   ├── config/config.go
│   │   ├── models/review.go
│   │   ├── services/
│   │   │   ├── sentiment.go         ← Amazon Comprehend
│   │   │   ├── summarization.go     ← Amazon Bedrock (GenAI)
│   │   │   ├── translation.go       ← Amazon Translate
│   │   │   ├── rag_service.go       ← RAG + vector search
│   │   │   ├── prompt_engineering.go ← All prompt techniques
│   │   │   ├── responsible_ai.go    ← Bias, explainability
│   │   │   └── security_governance.go ← IAM, audit, compliance
│   │   ├── pipeline/
│   │   │   └── data_ingestion.go    ← API / CSV / Stream / Voice
│   │   └── api/routes.go
│   │
│   └── ml-pipeline/                 ← Model training (Python)
│       └── services/
│           ├── clustering_service.py
│           ├── classification_service.py
│           ├── fraud_detection_service.py
│           ├── forecasting_service.py
│           ├── agentic_service.py
│           └── model_evaluation.py   ← ROUGE, BLEU, BERTScore
│
├── frontend/
│   └── src/components/
│       ├── Dashboard.jsx
│       ├── ReviewFeed.jsx
│       ├── AISummary.jsx
│       ├── MLMetrics.jsx
│       ├── GenAILab.jsx              ← Interactive prompt engineering
│       └── ResponsibleAI.jsx        ← Bias, guardrails, compliance
│
├── terraform/                       ← Infrastructure as Code
│   ├── main.tf                      ← Provider + backend
│   ├── ec2.tf                       ← API server
│   ├── s3.tf                        ← Data lake + model storage
│   ├── dynamodb.tf                  ← Review tables
│   ├── iam.tf                       ← Least-privilege policies
│   ├── sagemaker.tf                 ← ML notebook
│   ├── bedrock.tf                   ← Guardrails + logging
│   ├── monitoring.tf                ← Billing alarm + dashboard
│   └── outputs.tf                   ← Auto-generated .env
│
├── screenshots/                     ← Frontend demo screenshots
├── screenshots/aws/                 ← AWS deployment evidence
├── sample_data/reviews.json         ← 20 sample reviews (4 languages)
├── docs/                            ← Technical documentation
└── AWS_SETUP_GUIDE.md              ← Step-by-step deployment guide
```

---

## Running Locally

```bash
# Frontend (no AWS needed — uses mock data)
cd frontend
npm install
npm run dev
# Open http://localhost:3000

# Backend (requires AWS credentials)
cd backend/go-api
go mod tidy
go run .
# API at http://localhost:8080
```

---

## Deploying to AWS

```bash
cd terraform
terraform init
terraform plan        # preview changes
terraform apply       # deploy (~3 min)

# Get .env values
terraform output env_file_content

# When done
terraform destroy     # removes everything
```

Full guide: [AWS_SETUP_GUIDE.md](./AWS_SETUP_GUIDE.md)

---

## AI Capabilities

| Capability | AWS Service | Inference Type |
|-----------|------------|----------------|
| Sentiment scoring | Amazon Comprehend | Real-time |
| Key phrase extraction | Amazon Comprehend | Real-time |
| Review summarization | Amazon Bedrock (Claude) | Async |
| Response generation | Amazon Bedrock Agents | Async |
| Topic clustering | SageMaker (K-Means) | Batch |
| Spam detection | SageMaker (custom) | Serverless |
| Translation | Amazon Translate | Real-time |
| Voice transcription | Amazon Transcribe | Async |
| Trend forecasting | SageMaker (DeepAR+) | Batch |
| RAG Q&A | Bedrock + OpenSearch | Real-time |
| Content safety | Bedrock Guardrails | Real-time |

---

## Cost Estimate

| Scale | Monthly Cost | Per Review |
|-------|-------------|-----------|
| Demo (~1K reviews, local API) | ~$3–4 | $0.003 |
| Production (~50K reviews, EC2) | ~$35 | $0.0007 |
| Enterprise (~1M reviews) | ~$350 | $0.0004 |

vs. human review at $0.40/review — **AI is 100–1000x cheaper at scale.**

---

## License

MIT
