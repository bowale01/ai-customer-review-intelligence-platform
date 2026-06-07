# System Architecture

## Overview

The platform is split into three layers:
- **Go API** — production serving layer (fast, concurrent, low memory)
- **Python ML Pipeline** — training and experimentation layer
- **React Frontend** — interactive dashboard covering all 5 AIF-C01 domains

---

## Full Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           CLIENT LAYER                                        │
│                                                                               │
│   ┌──────────────────────────────────────────────────────────────────────┐   │
│   │                    React Dashboard (Port 3000)                        │   │
│   │                                                                        │   │
│   │  📊 Dashboard  │  💬 Reviews  │  🤖 AI Summary  │  📈 ML Metrics     │   │
│   │  🧪 GenAI Lab  │  🔒 Responsible AI                                  │   │
│   │                                                                        │   │
│   │  Domain 1      │  Domain 1    │  Domain 1-2     │  Domain 1          │   │
│   │  Domain 2-3    │  Domain 4-5                                          │   │
│   └──────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────┬───────────────────────────────────┘
                                          │ HTTP / WebSocket
┌─────────────────────────────────────────▼───────────────────────────────────┐
│                         API GATEWAY LAYER                                     │
│                                                                               │
│   ┌──────────────────────────────────────────────────────────────────────┐   │
│   │              Go API Server — Gin Framework (Port 8080)                │   │
│   │                                                                        │   │
│   │  POST /api/v1/reviews          → Ingest single review                 │   │
│   │  POST /api/v1/reviews/batch    → Ingest CSV/JSON batch                │   │
│   │  POST /api/v1/reviews/voice    → Start async transcription            │   │
│   │  POST /api/v1/analytics/sentiment → Real-time NLP                     │   │
│   │  POST /api/v1/analytics/summarize → GenAI summary                     │   │
│   │  POST /api/v1/analytics/translate → Multilingual                      │   │
│   │  POST /api/v1/analytics/insights  → Structured extraction             │   │
│   │  GET  /api/v1/pipeline/metrics    → MLOps monitoring                  │   │
│   └──────────────────────────────────────────────────────────────────────┘   │
└──────┬──────────┬──────────┬──────────┬──────────┬──────────────────────────┘
       │          │          │          │          │
       ▼          ▼          ▼          ▼          ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                          AWS AI/ML SERVICES LAYER                             │
│                                                                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐    │
│  │   Amazon     │  │   Amazon     │  │   Amazon     │  │   Amazon     │    │
│  │  Comprehend  │  │   Bedrock    │  │  SageMaker   │  │  Translate   │    │
│  │              │  │              │  │     AI       │  │              │    │
│  │ • Sentiment  │  │ • Claude 3   │  │ • Custom ML  │  │ • 75+ langs  │    │
│  │ • Key phrases│  │ • Titan      │  │ • Endpoints  │  │ • Neural MT  │    │
│  │ • Entities   │  │ • RAG/Agents │  │ • Training   │  │              │    │
│  │ • Language   │  │ • Guardrails │  │ • Monitoring │  │              │    │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘    │
│                                                                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐    │
│  │   Amazon     │  │   Amazon     │  │   Amazon     │  │   Amazon     │    │
│  │  Transcribe  │  │     Lex      │  │    Polly     │  │   Kinesis    │    │
│  │              │  │              │  │              │  │              │    │
│  │ • Speech→Text│  │ • Chatbot    │  │ • Text→Speech│  │ • Streaming  │    │
│  │ • Async jobs │  │ • Intent     │  │ • Accessibility│ │ • Real-time  │    │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘    │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
┌───────────────────────────────────▼─────────────────────────────────────────┐
│                              DATA LAYER                                       │
│                                                                               │
│  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────────────┐   │
│  │    DynamoDB      │  │       S3         │  │      OpenSearch          │   │
│  │                  │  │                  │  │                          │   │
│  │ • Reviews table  │  │ • Raw data lake  │  │ • Full-text search       │   │
│  │ • Analytics table│  │ • Model artifacts│  │ • Vector embeddings      │   │
│  │ • On-demand      │  │ • Transcriptions │  │ • Analytics queries      │   │
│  │ • GSI indexes    │  │ • Partitioned by │  │                          │   │
│  │                  │  │   year/month/day │  │                          │   │
│  └──────────────────┘  └──────────────────┘  └──────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────────┐
│                    PYTHON ML PIPELINE (Training Layer)                        │
│                    Runs separately — not part of live API                     │
│                                                                               │
│  clustering_service.py     → K-Means on Bedrock embeddings (unsupervised)    │
│  classification_service.py → SageMaker training jobs (supervised)            │
│  fraud_detection_service.py→ Isolation Forest anomaly detection              │
│  forecasting_service.py    → Time-series (DeepAR+ on SageMaker)              │
│  agentic_service.py        → Bedrock Agents multi-step reasoning             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Data Flow Diagrams

### 1. Real-Time Review Submission

```
Customer submits review
        │
        ▼
POST /api/v1/reviews (Go API)
        │
        ├─── Validate (business rules)
        ├─── Enrich (add metadata, word count, timestamps)
        ├─── Store raw → S3 (async goroutine, non-blocking)
        ├─── Store processed → DynamoDB
        │
        ▼
Return review_id to customer (< 50ms)
        │
        ▼ (async, background)
Comprehend → sentiment score
SageMaker  → category classification
Fraud detector → spam score
        │
        ▼
Update DynamoDB record with AI results
```

### 2. Batch Ingestion (CSV/JSON)

```
File upload → POST /api/v1/reviews/batch/csv
        │
        ▼
Parse CSV rows (Go csv.Reader)
        │
        ▼
Goroutine pool (concurrent processing)
  ├── Worker 1: Validate + Store rows 1-25
  ├── Worker 2: Validate + Store rows 26-50
  └── Worker N: ...
        │
        ▼
Return BatchIngestionResult {success, failed, review_ids}
```

### 3. Voice Review (Async Inferencing)

```
Customer records audio
        │
        ▼
Upload audio → S3 (s3://bucket/audio/filename.mp3)
        │
        ▼
POST /api/v1/reviews/voice
        │
        ▼
Start Transcribe job (async — returns job_name immediately)
        │
        ▼ (2-5 minutes later)
EventBridge notification → job complete
        │
        ▼
Retrieve transcript from S3
        │
        ▼
Ingest as standard text review → same pipeline
```

### 4. RAG Query Flow (Domain 3.1)

```
User question: "What is the return policy?"
        │
        ▼
Embed question → Bedrock Titan Embeddings → [0.23, -0.45, ...]
        │
        ▼
Vector similarity search → OpenSearch / in-memory store
        │
        ▼
Retrieve top-3 relevant documents
  ├── return_policy.txt (score: 0.94)
  ├── warranty.txt (score: 0.87)
  └── faq.txt (score: 0.71)
        │
        ▼
Inject documents into prompt:
  "Using ONLY these documents, answer: [question]
   Document 1: [return_policy content]
   Document 2: [warranty content]"
        │
        ▼
Bedrock Claude generates grounded answer
        │
        ▼
Calculate grounding score (hallucination risk assessment)
        │
        ▼
Return answer + source documents + grounding score
```

### 5. Agentic AI Flow (Domain 2.1)

```
Negative review received: "Broke after 3 days"
        │
        ▼
Agent OBSERVES: sentiment=negative, category=build_quality, urgency=high
        │
        ▼
Agent PLANS:
  1. Check order history
  2. Look up return policy
  3. Assess customer value
  4. Draft response
        │
        ▼
Agent ACTS (tool calls):
  Tool 1: get_order_history(user_id) → confirmed purchase 3 days ago
  Tool 2: get_policy(type="defective") → 90-day replacement, free shipping
  Tool 3: get_customer_value(user_id) → high-value customer
        │
        ▼
Agent GENERATES response (grounded in gathered context)
        │
        ▼
Human review (optional) → Send to customer
```

---

## AWS Services by AIF-C01 Domain

| Domain | AWS Service | How Used |
|--------|------------|----------|
| D1: AI/ML Fundamentals | SageMaker AI | Training, endpoints, experiments |
| D1: AI/ML Fundamentals | Amazon Comprehend | Managed NLP (sentiment, entities) |
| D2: GenAI | Amazon Bedrock | Claude for generation, Titan for embeddings |
| D2: GenAI | Bedrock Agents | Agentic AI autonomous workflows |
| D3: Foundation Models | Bedrock Knowledge Bases | RAG with managed vector store |
| D3: Foundation Models | Amazon OpenSearch | Vector database for embeddings |
| D3: Foundation Models | Bedrock Prompt Management | Prompt versioning and templates |
| D4: Responsible AI | SageMaker Clarify | Bias detection, SHAP explainability |
| D4: Responsible AI | Bedrock Guardrails | Content filtering, PII redaction |
| D4: Responsible AI | SageMaker Model Cards | Model transparency documentation |
| D4: Responsible AI | Amazon A2I | Human-in-the-loop review |
| D5: Security | IAM | Least-privilege roles and policies |
| D5: Security | AWS KMS | Encryption at rest |
| D5: Security | AWS CloudTrail | Audit logging for all API calls |
| D5: Security | Amazon Macie | PII detection in S3 |
| D5: Security | AWS PrivateLink | Private network access to AWS services |
| D5: Governance | AWS Config | Compliance rule monitoring |
| D5: Governance | AWS Audit Manager | Automated evidence collection |
| D5: Governance | AWS Artifact | Compliance reports and certifications |

---

## Security Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Security Layers                            │
│                                                               │
│  1. Network:  VPC + Private Subnets + PrivateLink            │
│  2. Identity: IAM Roles (least privilege, no root access)    │
│  3. Data:     KMS encryption at rest, TLS 1.3 in transit     │
│  4. App:      Bedrock Guardrails, prompt injection detection  │
│  5. Audit:    CloudTrail + S3 access logs (90-day retention) │
│  6. PII:      Amazon Macie scans + Comprehend PII detection  │
│  7. Compliance: AWS Config rules + Audit Manager             │
└─────────────────────────────────────────────────────────────┘
```

---

## Cost by Architecture Component

| Component | Demo (~1K reviews/mo) | Small Biz (~50K/mo) | Enterprise (~1M/mo) |
|-----------|----------------------|---------------------|---------------------|
| Comprehend | $1.00 | $50 | $1,000 |
| Bedrock (Claude Haiku) | $0.50 | $90 | $900 |
| Translate | $1.50 | $75 | $750 |
| SageMaker endpoint | $0 (skip) | $115 | $460 |
| DynamoDB + S3 | $0.02 | $2 | $50 |
| ECS Fargate (Go API) | $0–9 | $18 | $75 |
| Kinesis (streaming) | $0 (skip) | $0 (skip) | $75 |
| CloudWatch + monitoring | $0 | $5 | $30 |
| **Total** | **~$3–13/mo** | **~$355/mo** | **~$3,340/mo** |
| **Per review** | **$0.013** | **$0.007** | **$0.003** |

> **AWS Credits Note:** Demo project costs ~$3–13/month at demo scale (1K reviews/month).

> **Cost optimization tips:**
> - Use Claude Haiku instead of Sonnet (80% cheaper)
> - SageMaker Serverless Inference instead of always-on endpoints
> - Cache Comprehend results (same text = same result)
> - Batch process at night on Spot instances (60-70% discount)
